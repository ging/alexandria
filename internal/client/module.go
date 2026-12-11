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

// Package client wires the alexandria-client bounded context: stores, hub client, trust, sync, rules, edge (as L7 proxy or validator), GC and the admin API.
// Edge and Explainer are built without the hub client or DID resolver (DP-2, DP-5, DP-7, REQ-SYS-002, REQ-CLI-001, REQ-CLI-019).
package client

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/ging/alexandria/internal/client/adapters/authz_http"
	"github.com/ging/alexandria/internal/client/adapters/did_resolver"
	"github.com/ging/alexandria/internal/client/adapters/evaluator"
	"github.com/ging/alexandria/internal/client/adapters/events"
	"github.com/ging/alexandria/internal/client/adapters/http_hub"
	"github.com/ging/alexandria/internal/client/adapters/http_ui"
	"github.com/ging/alexandria/internal/client/adapters/metrics"
	"github.com/ging/alexandria/internal/client/adapters/package_fs"
	"github.com/ging/alexandria/internal/client/adapters/proxy_dsp"
	"github.com/ging/alexandria/internal/client/adapters/status_http"
	"github.com/ging/alexandria/internal/client/adapters/store_postgres"
	"github.com/ging/alexandria/internal/client/adapters/store_sqlite"
	"github.com/ging/alexandria/internal/client/adapters/sync_timer"
	"github.com/ging/alexandria/internal/client/app"
	"github.com/ging/alexandria/internal/client/config"
	"github.com/ging/alexandria/internal/client/domain"
	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/did"
	"github.com/ging/alexandria/internal/core/logx"
	"github.com/ging/alexandria/internal/core/timex"
	"github.com/ging/alexandria/internal/telemetry"
)

// Name identifies the alexandria-client bounded context in logs and startup reports.
const Name = "alexandria-client"

// persistence groups the three client storage ports and their underlying connection closer.
type persistence struct {
	continuity app.ContinuityStore
	rules      app.RuleStore
	agreements app.AgreementRepo
	closer     io.Closer
}

// Deps groups the configuration and runtime options of the client module.
type Deps struct {
	Config                 *config.Config
	StateDir               string
	Clock                  timex.Clock
	AllowInsecureLocalhost bool
	HubCA                  string
	Resolver               app.DIDResolver
	Logger                 *slog.Logger
	Tracer                 trace.Tracer
	Propagator             propagation.TextMapPropagator
}

// Module is the assembled alexandria-client context.
type Module struct {
	cfg      *config.Config
	syncer   *app.Sync
	gc       *app.GC
	status   *app.Status
	edge     *app.Edge
	store    io.Closer
	handlers map[string]http.Handler
	bg       sync.WaitGroup
	cancel   context.CancelFunc
}

// New assembles the module; a failing CFG-2 is returned as a coded error.
func New(deps Deps) (*Module, error) {
	cfg := deps.Config
	logger := logx.Default(deps.Logger)
	if err := os.MkdirAll(deps.StateDir, 0o750); err != nil {
		return nil, err
	}
	p, err := openPersistence(cfg.Database, deps.StateDir)
	if err != nil {
		return nil, err
	}
	closeOnErr := func(e error) (*Module, error) {
		_ = p.closer.Close()
		return nil, e
	}
	pkgs, err := package_fs.Open(filepath.Join(deps.StateDir, "packages"))
	if err != nil {
		return closeOnErr(err)
	}
	sink, err := events.OpenWithLogger(cfg.Events.Sink, logger)
	if err != nil {
		return closeOnErr(err)
	}
	ns, hubDID := cfg.NamespaceIRI(), did.DID(cfg.Trust.HubDID)
	resolver := deps.Resolver
	if resolver == nil {
		resolver = did_resolver.New(deps.AllowInsecureLocalhost)
	}
	hub, err := http_hub.New(cfg.Trust.Hub, cfg.Trust.Namespace, deps.HubCA)
	if err != nil {
		return closeOnErr(err)
	}
	reg := metrics.New()
	cell, rulesCell := &app.Cell{}, &app.RulesCell{}
	trust := app.NewHubTrust(hubDID, resolver, deps.Clock, cfg.DIDTTL, sink, ns)
	trust.Logger = logx.Component(logger, "trust")
	agreements := &app.Agreements{Repo: p.agreements, Events: sink, Clock: deps.Clock, Logger: logx.Component(logger, "agreements"), Namespace: ns}
	ev := &evaluator.Evaluator{Shacl: cfg.Shacl}
	audit := &app.Audit{Window: cfg.Audit.Window, Evaluator: ev, Events: sink, Clock: deps.Clock, Namespace: ns}
	status := &app.Status{Cell: cell, Rules: rulesCell, Trust: trust, Packages: pkgs, Events: sink, Clock: deps.Clock, Logger: logx.Component(logger, "status"), Namespace: ns, HubDID: hubDID}
	syncer := &app.Sync{
		Hub: hub, Trust: trust, Continuity: p.continuity, Packages: pkgs, Agreements: agreements, Audit: audit, Status: status,
		Cell: cell, Clock: deps.Clock, Events: sink, Logger: logx.Component(logger, "sync"), Namespace: ns, HubDID: hubDID, Context: cfg.Trust.Context,
	}
	rules := &app.Rules{Store: p.rules, Cell: rulesCell, Events: sink, Clock: deps.Clock, Logger: logx.Component(logger, "rules"), Namespace: ns, HasManagement: hasManagement(cfg)}
	if cerr := rules.Init(cfg.Rules.Seed); cerr != nil {
		return closeOnErr(cerr)
	}
	if err := syncer.Restore(); err != nil {
		return closeOnErr(err)
	}
	var up app.Upstream
	if !cfg.Validator() {
		if up, err = proxy_dsp.NewUpstream(cfg.Upstreams.DSP, cfg.Upstreams.Management); err != nil {
			return closeOnErr(err)
		}
	}
	explainer := app.Explainer{
		Snap: cell, Rules: rulesCell, Evaluator: ev, Agreements: p.agreements, Clock: deps.Clock,
		Settings: app.Settings{Namespace: ns, DefaultAction: cfg.DefaultAction, UnknownAgreement: cfg.UnknownAgreement},
	}
	edge := &app.Edge{Explainer: explainer, Upstream: up, Capture: agreements, Audit: audit, Events: sink, Metrics: reg, Logger: logx.Component(logger, "edge")}
	gc := &app.GC{Packages: pkgs, Agreements: agreements, Cell: cell, Events: sink, Clock: deps.Clock, Logger: logx.Component(logger, "gc"), Namespace: ns, Interval: cfg.GCInterval}
	adminMux := status_http.Admin{
		Status: status, Sync: syncer, Rules: rules, Explainer: &explainer, Agreements: agreements, Audit: audit, Cell: cell, Metrics: reg,
		Logger: logx.Component(logger, "http.admin"),
	}.Handler()
	adminRoot := http.NewServeMux()
	adminRoot.Handle("/", adminMux)
	if (http_ui.Handler{}).Register(adminRoot) {
		logger.Info("console enabled", "listener", "admin", "path", "/ui/")
	}
	handlers := map[string]http.Handler{
		"admin": telemetry.HTTPMiddleware(telemetry.HTTPOptions{
			Logger:     logger,
			Tracer:     deps.Tracer,
			Propagator: deps.Propagator,
			Component:  "http.admin",
			Listener:   "admin",
		}, adminRoot),
	}
	proxyLog, authzLog := logx.Component(logger, "proxy.dsp"), logx.Component(logger, "authz.http")
	for _, l := range []domain.Listener{domain.DSPIngress, domain.MgmtIngress, domain.DSPEgress} {
		if cfg.Validator() {
			handlers[string(l)] = authz_http.Handler{Edge: edge, Listener: l, Latency: reg, Logger: authzLog, Tracer: deps.Tracer}
			continue
		}
		handlers[string(l)] = proxy_dsp.Handler{Edge: edge, Listener: l, Latency: reg, Logger: proxyLog, Tracer: deps.Tracer}
	}
	if cfg.Validator() {
		logger.Info("validator mode: traffic listeners answer proxy checks and never forward; validate_response rules are not evaluated")
	}
	return &Module{cfg: cfg, syncer: syncer, gc: gc, status: status, edge: edge, store: p.closer, handlers: handlers}, nil
}

// openPersistence selects PostgreSQL when dbTarget is a postgres URI, or SQLite otherwise.
func openPersistence(dbTarget, stateDir string) (persistence, error) {
	if config.IsPostgresDSN(dbTarget) {
		pg, err := store_postgres.Open(dbTarget)
		if err != nil {
			return persistence{}, err
		}
		return persistence{continuity: pg, rules: store_postgres.Rules{S: pg}, agreements: store_postgres.Agreements{S: pg}, closer: pg}, nil
	}
	path := dbTarget
	if path == "" {
		path = filepath.Join(stateDir, "client.db")
	} else if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return persistence{}, err
	}
	sq, err := store_sqlite.Open(path)
	if err != nil {
		return persistence{}, err
	}
	return persistence{continuity: sq, rules: store_sqlite.Rules{S: sq}, agreements: store_sqlite.Agreements{S: sq}, closer: sq}, nil
}

// hasManagement reports whether mgmt-ingress rules have somewhere to go: an upstream, or in validator mode the listener an external proxy checks against.
func hasManagement(cfg *config.Config) bool {
	if cfg.Validator() {
		_, ok := cfg.Listeners[string(domain.MgmtIngress)]
		return ok
	}
	return cfg.Upstreams.Management != ""
}

// Coded returns the coded error of a startup failure, if any.
func Coded(err error) (*codes.Error, bool) { return codes.As(err) }

// Name returns the module identifier.
func (m *Module) Name() string { return Name }

// Handlers returns the HTTP handler map keyed by listener name.
func (m *Module) Handlers() map[string]http.Handler { return m.handlers }

// Sync exposes the synchronization use case.
func (m *Module) Sync() *app.Sync { return m.syncer }

// Status exposes the status use case.
func (m *Module) Status() *app.Status { return m.status }

// Edge exposes the hot path.
func (m *Module) Edge() *app.Edge { return m.edge }

// Describe returns the namespace IRI for startup reporting.
func (m *Module) Describe() (string, bool) { return m.cfg.NamespaceIRI(), true }

// Start launches the sync, GC and state-watch loop.
func (m *Module) Start(ctx context.Context) error {
	ctx, m.cancel = context.WithCancel(ctx)
	m.bg.Add(1)
	go func() {
		defer m.bg.Done()
		sync_timer.Run(ctx, m.syncer, m.gc, m.status, time.Second)
	}()
	return nil
}

// Close stops the background loop and closes the store.
func (m *Module) Close() error {
	if m.cancel != nil {
		m.cancel()
	}
	m.bg.Wait()
	return m.store.Close()
}
