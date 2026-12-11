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

// Package server wires the alexandria-server bounded context and manages its lifecycle.
// It connects SQLite or PostgreSQL, blobs, the file signer, the DID resolver, JWT/JWKS authentication and the /v1 and /pub handlers (DP-2, DP-4, DP-5, DP-11, REQ-HUB-008, REQ-HUB-032, REQ-HUB-033).
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/ging/alexandria/internal/core/did"
	"github.com/ging/alexandria/internal/core/logx"
	"github.com/ging/alexandria/internal/core/timex"
	"github.com/ging/alexandria/internal/dsl"
	"github.com/ging/alexandria/internal/server/adapters/blob_fs"
	"github.com/ging/alexandria/internal/server/adapters/compiler_dsl"
	"github.com/ging/alexandria/internal/server/adapters/compiler_poc"
	"github.com/ging/alexandria/internal/server/adapters/did_resolver"
	"github.com/ging/alexandria/internal/server/adapters/fetch_http"
	"github.com/ging/alexandria/internal/server/adapters/http_pub"
	"github.com/ging/alexandria/internal/server/adapters/http_ui"
	"github.com/ging/alexandria/internal/server/adapters/http_v1"
	"github.com/ging/alexandria/internal/server/adapters/httpx"
	"github.com/ging/alexandria/internal/server/adapters/jwt_jwks"
	"github.com/ging/alexandria/internal/server/adapters/postgres"
	"github.com/ging/alexandria/internal/server/adapters/scheduler"
	"github.com/ging/alexandria/internal/server/adapters/signer_file"
	"github.com/ging/alexandria/internal/server/adapters/sqlite"
	"github.com/ging/alexandria/internal/server/app"
	"github.com/ging/alexandria/internal/server/config"
	"github.com/ging/alexandria/internal/telemetry"
)

// Name identifies the alexandria-server bounded context in logs and startup reports.
const Name = "alexandria-server"

// closableStore combines the persistence port with resource cleanup on shutdown.
type closableStore interface {
	app.Store
	io.Closer
}

// Deps groups the configuration and optional port overrides for the server module.
type Deps struct {
	Config     config.Server
	Clock      timex.Clock
	Signer     app.KeySigner
	Tokens     http_v1.TokenVerifier
	Resolver   app.DIDResolver
	Logger     *slog.Logger
	Tracer     trace.Tracer
	Propagator propagation.TextMapPropagator
}

// Module is the assembled alexandria-server context with its HTTP surface and background scheduler.
type Module struct {
	hub     *app.Hub
	handler http.Handler
	store   closableStore
	clock   timex.Clock
	logger  *slog.Logger
	did     did.DID
	listen  string
	keyTick timex.Duration
	bg      sync.WaitGroup
	cancel  context.CancelFunc
}

// New assembles the alexandria-server module from its configuration and dependencies.
func New(deps Deps) (*Module, error) {
	cfg := deps.Config
	if !config.IsPostgresDSN(cfg.Storage.Database) {
		if err := os.MkdirAll(filepath.Dir(cfg.Storage.Database), 0o750); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(cfg.Signing.Key), 0o750); err != nil {
		return nil, err
	}
	signer := deps.Signer
	hubDID := did.DID(cfg.DID)
	if signer == nil {
		fs, err := signer_file.Load(cfg.Signing.Key, cfg.Signing.VerificationMethod)
		if err != nil {
			return nil, err
		}
		if hubDID == "" {
			hubDID = fs.KeyDID()
		}
		signer = fs
	}
	if hubDID == "" || did.OfURL(signer.VerificationMethod()) != hubDID {
		return nil, errors.New("server.json: signing.verification_method must be a method of did")
	}
	store, err := openStore(cfg.Storage.Database)
	if err != nil {
		return nil, err
	}
	blobs, err := blob_fs.New(cfg.Storage.Blobs)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	resolver := deps.Resolver
	if resolver == nil {
		resolver = did_resolver.Resolver{AllowInsecureLocalhost: cfg.DIDResolver.AllowInsecureLocalhost}
	}
	logger := logx.Default(deps.Logger)
	hub := app.New(app.Deps{
		Store: store, Blobs: blobs, Signer: signer, Resolver: resolver, Compiler: profileCompiler(cfg), Clock: deps.Clock,
		Logger:  logx.Component(logger, "hub"),
		Fetcher: fetch_http.Fetcher{Timeout: time.Duration(cfg.Timeout) * time.Second, Allow: cfg.Vocab.ProxyAllow, AllowInsecureLocalhost: cfg.Vocab.AllowInsecureLocalhost},
		Base:    cfg.Base, DID: hubDID, Context: cfg.Context(), Defaults: cfg.Defaults, VocabMaxSize: cfg.Vocab.MaxSize,
		AllowInsecureLocalhost: cfg.Vocab.AllowInsecureLocalhost,
	})
	tokens := deps.Tokens
	if tokens == nil {
		tokens = verifier(cfg, deps.Clock, logx.Component(logger, "auth.jwks"))
	}
	mux := http.NewServeMux()
	http_v1.Handler{Hub: hub, Tokens: tokens, Context: cfg.Context(), Base: cfg.Base, Logger: logx.Component(logger, "http.v1")}.Register(mux)
	didDoc, err := publishedDIDDocument(hubDID, signer, cfg.Signing.RetainedKeys)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	http_pub.Handler{Pub: hub.Publication, Problems: httpx.Problems{Context: cfg.Context(), Logger: logx.Component(logger, "http.pub")}, DIDDocument: didDoc}.Register(mux)
	ui := http_ui.Handler{Audience: cfg.Auth.Audience, Compiler: cfg.Compiler, HubDID: string(hubDID)}
	if len(cfg.Auth.Issuers) > 0 {
		ui.Issuer = cfg.Auth.Issuers[0].Iss
	}
	if ui.Register(mux) {
		logger.Info("console enabled", "url", cfg.Base+"/ui/")
	}
	hub.Keys.CheckSigningKey()
	wrapped := telemetry.HTTPMiddleware(telemetry.HTTPOptions{
		Logger:     logger,
		Tracer:     deps.Tracer,
		Propagator: deps.Propagator,
		Component:  "http",
		Listener:   "hub",
	}, httpx.WithDate(deps.Clock, mux))
	return &Module{
		hub: hub, handler: wrapped, store: store, clock: deps.Clock, logger: logger, did: hubDID,
		listen: cfg.Listen, keyTick: cfg.Defaults.Freshness.TTL / 2,
	}, nil
}

// publishedDIDDocument builds the did:web document of the hub from the active key and the retained rotated keys; nil for other DID methods.
func publishedDIDDocument(hubDID did.DID, signer app.KeySigner, retained []config.RetainedKey) ([]byte, error) {
	if hubDID.Method() != "web" {
		return nil, nil
	}
	keys := []did.PublicKey{{Kid: signer.VerificationMethod(), Key: signer.PublicKey()}}
	for _, r := range retained {
		k, err := did.DecodeMultikey(r.PublicKeyMultibase)
		if err != nil {
			return nil, fmt.Errorf("signing.retained_keys %s: %w", r.VerificationMethod, err)
		}
		if did.OfURL(r.VerificationMethod) != hubDID {
			return nil, fmt.Errorf("signing.retained_keys %s is not a method of %s", r.VerificationMethod, hubDID)
		}
		keys = append(keys, did.PublicKey{Kid: r.VerificationMethod, Key: k})
	}
	return json.Marshal(did.NewDocument(hubDID, keys))
}

// openStore opens a PostgreSQL store when target is a postgres URI, or a SQLite database otherwise.
func openStore(target string) (closableStore, error) {
	if config.IsPostgresDSN(target) {
		return postgres.Open(target)
	}
	return sqlite.Open(target)
}

// verifier builds the jwt_jwks token verifier from server.json.
func verifier(cfg config.Server, c timex.Clock, logger *slog.Logger) *jwt_jwks.Verifier {
	v := &jwt_jwks.Verifier{
		Audience: cfg.Auth.Audience, Algorithms: cfg.Auth.Algorithms, AdminClaim: cfg.Auth.AdminClaim.Claim, AdminValue: cfg.Auth.AdminClaim.Value,
		Skew: cfg.Skew, CacheTTL: cfg.JWKSTTL, Clock: c, Logger: logger,
	}
	for _, i := range cfg.Auth.Issuers {
		v.Issuers = append(v.Issuers, jwt_jwks.Issuer{Iss: i.Iss, DiscoveryURL: i.DiscoveryURL})
	}
	return v
}

// profileCompiler selects the draft compiler: the YAML profile language (dsl, the default) or the PoC JSON drafts (poc).
func profileCompiler(cfg config.Server) app.ProfileCompiler {
	if cfg.Compiler == "poc" {
		return compiler_poc.Compiler{Defaults: cfg.Defaults}
	}
	c := compiler_dsl.Compiler{Defaults: cfg.Defaults}
	if cfg.VendorDir != "" {
		c.Vendor = dsl.FSVendor{FS: os.DirFS(cfg.VendorDir)}
	}
	return c
}

// Name returns the module identifier.
func (m *Module) Name() string { return Name }

// Hub exposes the assembled server use cases.
func (m *Module) Hub() *app.Hub { return m.hub }

// Handler returns the HTTP handler mounting /v1 and /pub.
func (m *Module) Handler() http.Handler { return m.handler }

// DID returns the hub DID.
func (m *Module) DID() did.DID { return m.did }

// Describe returns the hub DID for startup reporting.
func (m *Module) Describe() (string, bool) { return string(m.did), m.did != "" }

// Start launches the listing and signing-key scheduler in the background.
func (m *Module) Start(ctx context.Context) error {
	ctx, m.cancel = context.WithCancel(ctx)
	m.bg.Add(1)
	go func() {
		defer m.bg.Done()
		scheduler.Run(ctx, m.hub, m.clock, time.Second, m.keyTick, m.logger)
	}()
	return nil
}

// Close stops the background scheduler and closes the underlying SQLite store.
func (m *Module) Close() error {
	if m.cancel != nil {
		m.cancel()
	}
	m.bg.Wait()
	if m.store != nil {
		return m.store.Close()
	}
	return nil
}
