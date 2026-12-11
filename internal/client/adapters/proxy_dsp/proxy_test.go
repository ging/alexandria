/*
 * Copyright (C) 2026 - Universidad Politécnica de Madrid - UPM
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

// Tests of the L7 proxy: requests and responses cross it byte for byte, egress captures agreements, admin stays off DSP.
// Realise T-SYS-003, T-CLI-014 and T-CLI-019 with a recording connector behind httptest (§4.2, §4.8).
package proxy_dsp_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"

	"github.com/ging/alexandria/internal/client/adapters/proxy_dsp"
	"github.com/ging/alexandria/internal/client/domain"
	"github.com/ging/alexandria/internal/testkit"
)

// capture records the last request seen by a handler.
type capture struct {
	mu     sync.Mutex
	header http.Header
	body   []byte
	host   string
	path   string
}

// wrap records the request before calling next.
func (c *capture) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c.mu.Lock()
		c.header, c.body, c.host, c.path = r.Header.Clone(), b, r.Host, r.URL.Path
		c.mu.Unlock()
		r.Body = io.NopCloser(bytes.NewReader(b))
		next.ServeHTTP(w, r)
	})
}

// connectorBody is the fixed answer of the fake connector, with odd spacing to detect re-serialization.
var connectorBody = []byte("{ \"@type\" : \"ContractNegotiation\",\n  \"state\":\"REQUESTED\" }")

// setup returns a synced F6 client whose upstream is a real connector, and the proxy and connector captures.
func setup(t *testing.T, at string) (*testkit.Client, *httptest.Server, *capture, *capture) {
	t.Helper()
	s := testkit.NewServer(t, "2026-08-01T00:00:00Z")
	s.PublishF6(t)
	c := testkit.NewClient(t, s)
	s.Clock.Set(at)
	if err := c.Sync.Run(); err != nil {
		t.Fatal(err)
	}
	atConnector := &capture{}
	conn := httptest.NewServer(atConnector.wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Connector", "1")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(connectorBody)
	})))
	t.Cleanup(conn.Close)
	up, _ := proxy_dsp.NewUpstream(conn.URL+"/protocol", "")
	c.Edge.Upstream = up
	atProxy := &capture{}
	proxy := httptest.NewServer(atProxy.wrap(proxy_dsp.Handler{Edge: c.Edge, Listener: domain.DSPIngress}))
	t.Cleanup(proxy.Close)
	return c, proxy, atProxy, atConnector
}

// post sends a body with custom headers and returns the status, headers and body.
func post(t *testing.T, base, path string, body []byte) (int, http.Header, []byte) {
	t.Helper()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, base+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer counterparty-token")
	req.Header.Set("Content-Type", "application/json")
	req.Header["x-odd-CASE"] = []string{"kept"}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, b
}

func TestT_SYS_003_RequestForwardedByteForByte(t *testing.T) {
	_, proxy, atProxy, atConn := setup(t, "2026-10-10T12:00:00Z")
	body := append(testkit.ContractRequest("odrl:use"), []byte("\n  ")...)
	_, _, _ = post(t, proxy.URL, "/negotiations/request", body)
	if !bytes.Equal(atConn.body, body) || !reflect.DeepEqual(atConn.header, atProxy.header) || atConn.host != atProxy.host || atConn.path != "/protocol/negotiations/request" {
		t.Fatalf("request changed:\nproxy %v %q\nconn  %v %q", atProxy.header, atProxy.host, atConn.header, atConn.host)
	}
}

func TestT_CLI_014_ResponseUnchangedExceptVerdict(t *testing.T) {
	_, proxy, _, _ := setup(t, "2026-10-10T12:00:00Z")
	st, h, b := post(t, proxy.URL, testkit.ContractRequestPath, testkit.ContractRequest("odrl:use"))
	if !bytes.Equal(b, connectorBody) || st != 201 || h.Get("X-Connector") != "1" || h.Get(domain.HeaderName) != "" {
		t.Fatalf("forward changed the response: %d %v %q", st, h, b)
	}
	_, h, b = post(t, proxy.URL, testkit.ContractRequestPath, testkit.ContractRequest("ex:access"))
	if !bytes.Equal(b, connectorBody) || h.Get(domain.HeaderName) == "" {
		t.Fatalf("forward-notice: %v %q", h, b)
	}
}

func TestT_CLI_019_AdminNotServedOnDSP(t *testing.T) {
	_, proxy, _, atConn := setup(t, "2026-10-10T12:00:00Z")
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, proxy.URL+"/status", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if atConn.path != "/protocol/status" || resp.StatusCode != http.StatusCreated {
		t.Fatalf("/status on dsp-ingress did not reach the connector: %s %d", atConn.path, resp.StatusCode)
	}
}

func TestEgressForwardProxyCapturesProviderAgreement(t *testing.T) {
	c, _, _, atConn := setup(t, "2026-10-10T12:00:00Z")
	c.SetMode(t, "contract-agreement-out", domain.Enforce)
	egress := httptest.NewServer(proxy_dsp.Handler{Edge: c.Edge, Listener: domain.DSPEgress})
	defer egress.Close()
	pu, _ := url.Parse(egress.URL)
	cl := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}}
	conn, _ := url.Parse(c.Edge.Upstream.(*proxy_dsp.Upstream).DSP.String())
	target := conn.Scheme + "://" + conn.Host + "/negotiations/c-1/agreement"
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, target, bytes.NewReader(testkit.AgreementMessage("urn:uuid:A1", "ex:access", "")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	e, ok, _ := c.Repo.Get("urn:uuid:A1")
	if atConn.path != "/negotiations/c-1/agreement" || !ok || e.Role != "provider" || e.Version != "1.0.0" {
		t.Fatalf("egress: path %s entry %+v", atConn.path, e)
	}
}
