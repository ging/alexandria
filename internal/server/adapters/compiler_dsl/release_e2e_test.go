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

// End-to-end release of a DSL bundle over the real /v1 and /pub adapters: draft, validate, propose, approve, then dereference every artefact.
// Fixtures: testdata/deploytour.yaml (mobility ODRL profile plus DSP 2025-1), the shipped deploy/vendor tree and a testkit HTTP hub on namespace deploytour.
package compiler_dsl_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/pkgv"
	"github.com/ging/alexandria/internal/dsl"
	"github.com/ging/alexandria/internal/server/adapters/compiler_dsl"
	"github.com/ging/alexandria/internal/server/app"
	"github.com/ging/alexandria/internal/testkit"
)

// dtNS is the namespace slug the bundle is released into.
const dtNS = "deploytour"

// dtT0 is the instant of the release.
const dtT0 = "2026-12-01T10:00:00Z"

// dtVendorDir is the vendored-profile tree baked into the server image at /etc/alexandria/vendor.
const dtVendorDir = "../../../../deploy/vendor"

// dtExpected lists every package path a release of the bundle must publish.
var dtExpected = []string{
	"profiles/dsp/vendored/2025-1/context.jsonld",
	"profiles/dsp/vendored/2025-1/dsp-messages.schema.json",
	"profiles/odrl/mobility/1.0.0/context.jsonld",
	"profiles/odrl/mobility/1.0.0/prof.ttl",
	"profiles/odrl/mobility/1.0.0/schema.json",
	"profiles/odrl/mobility/1.0.0/shapes.ttl",
	"profiles/odrl/mobility/1.0.0/spec.html",
	"profiles/odrl/mobility/1.0.0/vocab.ttl",
	"sources/draft.yaml",
	"space/prof.ttl",
	"space/shacl-union.ttl",
	"space/spec.html",
}

// hasArtifact matches the artefact links of a PROF manifest.
var hasArtifact = regexp.MustCompile(`prof:hasArtifact <([^>]+)>`)

// dtCandidate is the projection of a candidate returned by :propose.
type dtCandidate struct {
	ID      string      `json:"id"`
	Version string      `json:"version"`
	Class   string      `json:"class"`
	Files   []pkgv.File `json:"files"`
}

// dtBundle reads the deploytour bundle.
func dtBundle(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/deploytour.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// dtCompiler is the server's DSL compiler wired as module.go does for vendor_dir.
func dtCompiler() compiler_dsl.Compiler {
	return compiler_dsl.Compiler{Defaults: lifecycle.Defaults(), Vendor: dsl.FSVendor{FS: os.DirFS(dtVendorDir)}}
}

// dtHubOn starts an HTTP hub with compiler c on store (memory when nil), with namespace deploytour and steward Sergio.
func dtHubOn(t *testing.T, c app.ProfileCompiler, store app.Store) *testkit.HTTPServer {
	t.Helper()
	h := testkit.NewHTTPServerOn(t, dtT0, c, store)
	if st, _, b := h.Do(t, "POST", "/v1/namespaces", h.AnaTok, []byte(`{"slug":"`+dtNS+`"}`), nil); st != 201 {
		t.Fatalf("create namespace: %d %s", st, b)
	}
	if st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/stewards", h.AnaTok, []byte(`{"iss":"`+h.IDP.Issuer+`","sub":"sergio"}`), nil); st != 201 {
		t.Fatalf("assign steward: %d %s", st, b)
	}
	return h
}

// dtHub starts the in-memory deploytour hub.
func dtHub(t *testing.T) *testkit.HTTPServer { return dtHubOn(t, dtCompiler(), nil) }

// lastSegment returns the id at the end of an IRI or Location header.
func lastSegment(iri string) string { return iri[strings.LastIndex(iri, "/")+1:] }

// dtPost sends a draft as YAML and returns its id, failing unless it is created.
func dtPost(t *testing.T, h *testkit.HTTPServer, doc []byte) string {
	t.Helper()
	st, hdr, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/drafts", h.SergioTok, doc, map[string]string{"Content-Type": "application/yaml"})
	if st != 201 {
		t.Fatalf("draft: %d %s", st, b)
	}
	return lastSegment(hdr.Get("Location"))
}

// dtPropose freezes a draft into a candidate.
func dtPropose(t *testing.T, h *testkit.HTTPServer, draftID string) dtCandidate {
	t.Helper()
	st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/drafts/"+draftID+":propose", h.SergioTok, nil, nil)
	if st != 201 {
		t.Fatalf("propose: %d %s", st, b)
	}
	var c dtCandidate
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// dtRelease publishes the bundle and returns the signed manifest of 1.0.0.
func dtRelease(t *testing.T, h *testkit.HTTPServer) pkgv.Manifest {
	t.Helper()
	c := dtPropose(t, h, dtPost(t, h, dtBundle(t)))
	if st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/candidates/"+lastSegment(c.ID)+":approve", h.SergioTok, nil, nil); st != 201 {
		t.Fatalf("approve: %d %s", st, b)
	}
	st, _, b := h.Do(t, "GET", "/v1/namespaces/"+dtNS+"/versions/1.0.0", h.SergioTok, nil, nil)
	if st != 200 {
		t.Fatalf("record: %d %s", st, b)
	}
	var rec struct {
		Subject struct {
			Manifest string `json:"manifest"`
		} `json:"credentialSubject"`
	}
	_ = json.Unmarshal(b, &rec)
	st, _, b = h.Do(t, "GET", "/pub/packages/"+strings.TrimPrefix(rec.Subject.Manifest, "ni:///sha-256;")+"/manifest.json", "", nil, nil)
	if st != 200 {
		t.Fatalf("manifest: %d %s", st, b)
	}
	m, err := pkgv.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return m.Subject
}

// pathsOf returns the sorted paths of package files.
func pathsOf(fs []pkgv.File) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Path)
	}
	sort.Strings(out)
	return out
}

// fileByPath returns the manifest entry of a path.
func fileByPath(t *testing.T, fs []pkgv.File, path string) pkgv.File {
	t.Helper()
	for _, f := range fs {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("%s not in package", path)
	return pkgv.File{}
}

// pubGet dereferences an absolute hub IRI against the test server.
func pubGet(t *testing.T, h *testkit.HTTPServer, iri string) (int, string, []byte) {
	t.Helper()
	if !strings.HasPrefix(iri, testkit.Base+"/") {
		t.Fatalf("%s is not served by hub %s", iri, testkit.Base)
	}
	st, hdr, b := h.Do(t, "GET", strings.TrimPrefix(iri, testkit.Base), "", nil, nil)
	return st, hdr.Get("Content-Type"), b
}

// code extracts the problem code of the first finding or of the problem itself.
func code(b []byte) string {
	var p struct {
		Code     string `json:"code"`
		Findings []struct {
			Code string `json:"code"`
		} `json:"findings"`
	}
	_ = json.Unmarshal(b, &p)
	if len(p.Findings) > 0 {
		return p.Findings[0].Code
	}
	return p.Code
}

func TestDeploytourDraftValidates(t *testing.T) {
	h := dtHub(t)
	id := dtPost(t, h, dtBundle(t))
	st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/drafts/"+id+":validate", h.SergioTok, nil, nil)
	var rep struct {
		Valid    bool              `json:"valid"`
		Class    string            `json:"class"`
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(b, &rep); st != 200 || err != nil || !rep.Valid || rep.Class != "initial" || len(rep.Findings) != 0 {
		t.Fatalf("validate: %d %s", st, b)
	}
}

func TestDeploytourCandidateCarriesEveryArtefact(t *testing.T) {
	h := dtHub(t)
	c := dtPropose(t, h, dtPost(t, h, dtBundle(t)))
	if got := pathsOf(c.Files); !slices.Equal(got, dtExpected) {
		t.Fatalf("candidate files\n got %v\nwant %v", got, dtExpected)
	}
	for _, f := range c.Files {
		st, _, b := h.Do(t, "GET", "/v1/namespaces/"+dtNS+"/candidates/"+lastSegment(c.ID)+"/files/"+f.Path, h.SergioTok, nil, nil)
		if st != 200 || len(b) == 0 {
			t.Errorf("candidate file %s: %d (%d bytes)", f.Path, st, len(b))
		}
	}
}

func TestDeploytourReleaseServesEveryArtefact(t *testing.T) {
	h := dtHub(t)
	m := dtRelease(t, h)
	if got := pathsOf(m.Files); !slices.Equal(got, dtExpected) {
		t.Fatalf("manifest files\n got %v\nwant %v", got, dtExpected)
	}
	for _, f := range m.Files {
		st, hdr, b := h.Do(t, "GET", "/pub/"+dtNS+"/1.0.0/"+f.Path, "", nil, nil)
		sum := sha256.Sum256(b)
		switch {
		case st != 200:
			t.Errorf("%s: status %d", f.Path, st)
		case hdr.Get("Content-Type") != f.MediaType:
			t.Errorf("%s: content type %q, manifest says %q", f.Path, hdr.Get("Content-Type"), f.MediaType)
		case hex.EncodeToString(sum[:]) != f.Digest.Hex():
			t.Errorf("%s: bytes do not match manifest digest", f.Path)
		}
		if st, _, _ := h.Do(t, "GET", "/pub/blobs/sha256/"+f.Digest.Hex(), "", nil, nil); st != 200 {
			t.Errorf("%s: blob status %d", f.Path, st)
		}
	}
}

func TestDeploytourManifestKeepsGates(t *testing.T) {
	m := dtRelease(t, dtHub(t))
	gates := map[string][]string{
		"profiles/odrl/mobility/1.0.0/schema.json":              {"policy_intake"},
		"profiles/odrl/mobility/1.0.0/shapes.ttl":               {"policy_intake"},
		"profiles/dsp/vendored/2025-1/dsp-messages.schema.json": {"dsp_message"},
	}
	for path, want := range gates {
		if got := fileByPath(t, m.Files, path).AppliesTo; !slices.Equal(got, want) {
			t.Errorf("%s applies_to %v, want %v", path, got, want)
		}
	}
	if u := fileByPath(t, m.Files, "profiles/odrl/mobility/1.0.0/context.jsonld").URL; u != testkit.Base+"/pub/"+dtNS+"/profiles/odrl/mobility/context.jsonld" {
		t.Errorf("odrl context url %q", u)
	}
}

func TestDeploytourSlotsAreMandatory(t *testing.T) {
	slots := dtRelease(t, dtHub(t)).Slots
	if len(slots) != 2 {
		t.Fatalf("slots %+v", slots)
	}
	want := map[string]string{"dsp": "dsp_message", "odrl": "policy_intake"}
	for _, s := range slots {
		if s.Obligation != "mandatory" || !slices.Equal(s.AppliesTo, []string{want[s.Slot]}) {
			t.Errorf("slot %+v", s)
		}
	}
}

func TestDeploytourSpaceLinksResolveOnHub(t *testing.T) {
	h := dtHub(t)
	dtRelease(t, h)
	_, _, prof := h.Do(t, "GET", "/pub/"+dtNS+"/1.0.0/space/prof.ttl", "", nil, nil)
	var got, want []string
	for _, l := range hasArtifact.FindAllSubmatch(prof, -1) {
		got = append(got, strings.TrimPrefix(string(l[1]), testkit.Base+"/pub/"+dtNS+"/1.0.0/"))
		if st, _, _ := pubGet(t, h, string(l[1])); st != 200 {
			t.Errorf("%s: status %d", l[1], st)
		}
	}
	for _, p := range dtExpected {
		if strings.HasPrefix(p, "profiles/") {
			want = append(want, p)
		}
	}
	if sort.Strings(got); !slices.Equal(got, want) {
		t.Fatalf("space/prof.ttl links\n got %v\nwant %v", got, want)
	}
}

func TestT_HUB_034_DeploytourProfileLinksResolveOnHub(t *testing.T) {
	h := dtHub(t)
	dtRelease(t, h)
	_, _, prof := h.Do(t, "GET", "/pub/"+dtNS+"/1.0.0/profiles/odrl/mobility/1.0.0/prof.ttl", "", nil, nil)
	links := hasArtifact.FindAllSubmatch(prof, -1)
	if len(links) != 5 {
		t.Fatalf("%d artefact links in the profile prof.ttl", len(links))
	}
	for _, l := range links {
		st, hdr, _ := h.Do(t, "GET", strings.TrimPrefix(string(l[1]), testkit.Base), "", nil, nil)
		if st == 303 {
			st, _, _ = h.Do(t, "GET", hdr.Get("Location"), "", nil, nil)
		}
		if st != 200 {
			t.Errorf("%s: status %d", l[1], st)
		}
	}
}

func TestT_HUB_016_DeploytourHeadRedirectsToProfileContext(t *testing.T) {
	h := dtHub(t)
	dtRelease(t, h)
	st, hdr, _ := h.Do(t, "GET", "/pub/"+dtNS, "", nil, nil)
	if want := "/pub/" + dtNS + "/1.0.0/profiles/odrl/mobility/1.0.0/context.jsonld"; st != 303 || hdr.Get("Location") != want {
		t.Fatalf("head: %d %q, want %q", st, hdr.Get("Location"), want)
	}
}

func TestT_HUB_034_DeploytourContextURLResolves(t *testing.T) {
	h := dtHub(t)
	dtRelease(t, h)
	st, hdr, _ := h.Do(t, "GET", "/pub/"+dtNS+"/profiles/odrl/mobility/context.jsonld", "", nil, nil)
	if want := "/pub/" + dtNS + "/1.0.0/profiles/odrl/mobility/1.0.0/context.jsonld"; st != 303 || hdr.Get("Location") != want {
		t.Fatalf("context route: %d %q, want %q", st, hdr.Get("Location"), want)
	}
	if st, _, _ := h.Do(t, "GET", hdr.Get("Location"), "", nil, nil); st != 200 {
		t.Fatalf("target: %d", st)
	}
}

func TestT_HUB_034_DeploytourVersionedProfileFileResolves(t *testing.T) {
	h := dtHub(t)
	dtRelease(t, h)
	st, hdr, _ := h.Do(t, "GET", "/pub/"+dtNS+"/profiles/odrl/mobility/1.0.0/schema.json", "", nil, nil)
	if want := "/pub/" + dtNS + "/1.0.0/profiles/odrl/mobility/1.0.0/schema.json"; st != 303 || hdr.Get("Location") != want {
		t.Fatalf("versioned route: %d %q, want %q", st, hdr.Get("Location"), want)
	}
	if st, _, _ := h.Do(t, "GET", "/pub/"+dtNS+"/profiles/odrl/mobility/9.9.9/schema.json", "", nil, nil); st != 404 {
		t.Fatalf("unknown profile version: %d", st)
	}
}

func TestSpaceBaseURLOfAnotherNamespaceIsRejected(t *testing.T) {
	h := dtHub(t)
	doc := bytes.Replace(dtBundle(t), []byte("base_url: "+testkit.Base+"/pub/"+dtNS+"\n"), []byte("base_url: "+testkit.Base+"/pub/mobility\n"), 1)
	st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/drafts", h.SergioTok, doc, map[string]string{"Content-Type": "application/yaml"})
	if st != 422 || code(b) != string(codes.SpaceBaseURLMismatch) {
		t.Fatalf("got %d %s", st, b)
	}
}

func TestBundleWithoutVendoredDSPIsRejected(t *testing.T) {
	h := dtHubOn(t, compiler_dsl.Compiler{Defaults: lifecycle.Defaults()}, nil)
	st, _, b := h.Do(t, "POST", "/v1/namespaces/"+dtNS+"/drafts", h.SergioTok, dtBundle(t), map[string]string{"Content-Type": "application/yaml"})
	if st != 422 || code(b) != dsl.CodeBindingUnresolved {
		t.Fatalf("got %d %s", st, b)
	}
}
