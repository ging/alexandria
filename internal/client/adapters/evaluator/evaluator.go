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

// Package evaluator is the Edge Client evaluator: runs json-schema artefacts on JSON and shacl artefacts on the expanded message, offline.
// Expansion resolves only manifest contexts; shapes compile once per package file; SHACL severities are kept (REQ-CLI-010, REQ-CLI-011, REQ-CLI-035).
package evaluator

import (
	"context"
	"sync"
	"time"

	"github.com/ging/alexandria/internal/client/app"
	"github.com/ging/alexandria/internal/client/domain"
	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/jsonld"
	"github.com/ging/alexandria/internal/core/pkgv"
	"github.com/ging/alexandria/internal/core/schemas"
	"github.com/ging/alexandria/internal/core/shacl"
)

// SHACL rollout modes of the operator; a conforming client runs in enforce.
const (
	ShaclEnforce = "enforce"
	ShaclWarn    = "warn"
	ShaclOff     = "off"
)

// shaclTimeout bounds one SHACL validation so a pathological message cannot stall a gate.
const shaclTimeout = 2 * time.Second

// Evaluator compiles package artefacts once and validates messages without network; Shacl is the rollout mode (enforce by default).
type Evaluator struct {
	Shacl   string
	schemas sync.Map
	shapes  sync.Map
	loaders sync.Map
}

var _ app.Evaluator = (*Evaluator)(nil)

// Evaluate is evaluate(m, g, v): every mandatory or recommended slot of the gate, each artefact of the slot for that gate.
func (e *Evaluator) Evaluate(m domain.Message, g domain.Gate, p *pkgv.Package) domain.EvalResult {
	if p == nil {
		return domain.EvalResult{Findings: []domain.Finding{{Slot: "package", Source: "loader", Severity: "Violation", Message: "package not available"}}}
	}
	res := domain.EvalResult{Pass: true}
	for _, s := range p.Slots {
		if (s.Obligation != "mandatory" && s.Obligation != "recommended") || !contains(s.AppliesTo, string(g)) {
			continue
		}
		var found []domain.Finding
		for _, f := range p.Manifest.Files {
			if f.Slot == s.Slot && contains(f.AppliesTo, string(g)) {
				found = append(found, e.apply(m, g, p, f, s.Slot)...)
			}
		}
		violated := false
		for _, f := range found {
			violated = violated || f.Severity == "Violation"
			res.ShaclWarnings = res.ShaclWarnings || (f.Source == "shacl" && f.Severity == "Warning")
		}
		if violated && s.Obligation == "mandatory" {
			res.Pass = false
		}
		if violated && s.Obligation == "recommended" {
			res.RecommendedViolations = true
		}
		res.Findings = append(res.Findings, found...)
	}
	return res
}

// apply runs one artefact: json-schema on the envelope (dsp_message) or the selected node, shacl on the expanded whole message.
func (e *Evaluator) apply(m domain.Message, g domain.Gate, p *pkgv.Package, f pkgv.File, slot string) []domain.Finding {
	switch f.Role {
	case pkgv.RoleJSONSchema:
		return e.jsonSchema(m, g, p, f, slot)
	case pkgv.RoleSHACL:
		return e.shacl(m.Root, p, f, slot)
	}
	return nil
}

// jsonSchema validates JSON with a compiled package schema; each error is a Violation.
func (e *Evaluator) jsonSchema(m domain.Message, g domain.Gate, p *pkgv.Package, f pkgv.File, slot string) []domain.Finding {
	key := string(p.Digest) + "|" + f.Path
	s, ok := e.schemas.Load(key)
	if !ok {
		c, err := schemas.Compile(p.Raw.Content[f.Path])
		if err != nil {
			return []domain.Finding{{Slot: slot, Source: "json-schema", Severity: "Violation", Message: "schema " + f.Path + ": " + err.Error()}}
		}
		s, _ = e.schemas.LoadOrStore(key, c)
	}
	target := m.Selected
	if g == domain.GateDSP {
		target = m.Root
	}
	var out []domain.Finding
	for _, l := range s.(*schemas.Schema).Errors(target) {
		out = append(out, domain.Finding{Slot: slot, Source: "json-schema", Severity: "Violation", Path: l.Path, Message: l.Message})
	}
	return out
}

// shacl expands the message with the package contexts, converts it to RDF and validates it; engine failures fail closed.
func (e *Evaluator) shacl(root []byte, p *pkgv.Package, f pkgv.File, slot string) []domain.Finding {
	if e.Shacl == ShaclOff {
		return nil
	}
	nq, err := jsonld.ToNQuads(root, e.loader(p))
	if err != nil {
		if url, ok := jsonld.MissingContext(err); ok {
			return []domain.Finding{{Slot: slot, Source: "loader", Severity: "Violation", Message: "@context " + url + " is not in the package", Code: codes.ContextNotInPackage}}
		}
		return []domain.Finding{{Slot: slot, Source: "loader", Severity: "Violation", Message: "JSON-LD expansion failed: " + err.Error()}}
	}
	sh, err := e.compiled(p, f)
	if err != nil {
		return []domain.Finding{{Slot: slot, Source: "shacl", Severity: "Violation", Message: "shapes " + f.Path + ": " + err.Error()}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), shaclTimeout)
	defer cancel()
	results, err := sh.Validate(ctx, nq)
	if err != nil {
		return []domain.Finding{{Slot: slot, Source: "shacl", Severity: "Violation", Message: "SHACL validation failed: " + err.Error()}}
	}
	out := make([]domain.Finding, 0, len(results))
	for _, r := range results {
		sev := r.Severity
		// Warn mode is an operator rollout setting: violations are reported without blocking.
		if e.Shacl == ShaclWarn && sev == shacl.Violation {
			sev = shacl.Warning
		}
		out = append(out, domain.Finding{Slot: slot, Source: "shacl", Severity: sev, Focus: r.FocusNode, Path: r.Path, Message: r.Message})
	}
	return out
}

// compiled returns the compiled shapes of a package file.
func (e *Evaluator) compiled(p *pkgv.Package, f pkgv.File) (*shacl.Shapes, error) {
	key := string(p.Digest) + "|" + f.Path
	if s, ok := e.shapes.Load(key); ok {
		return s.(*shacl.Shapes), nil
	}
	s, err := shacl.Compile(p.Raw.Content[f.Path])
	if err != nil {
		return nil, err
	}
	v, _ := e.shapes.LoadOrStore(key, s)
	return v.(*shacl.Shapes), nil
}

// loader returns the offline loader of a package: only the contexts its manifest declares with url.
func (e *Evaluator) loader(p *pkgv.Package) *jsonld.Loader {
	if l, ok := e.loaders.Load(p.Digest); ok {
		return l.(*jsonld.Loader)
	}
	l := jsonld.NewLoader()
	for _, f := range p.Manifest.Files {
		if f.URL != "" {
			_ = l.Add(f.URL, p.Raw.Content[f.Path])
		}
	}
	v, _ := e.loaders.LoadOrStore(p.Digest, l)
	return v.(*jsonld.Loader)
}

// contains reports whether xs holds x.
func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
