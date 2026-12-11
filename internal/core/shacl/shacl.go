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

// Package shacl validates RDF graphs with SHACL Core shapes through goRDFlib, offline and without SHACL-SPARQL, SHACL-AF or SHACL-JS.
// The compiler uses it to parse and check shapes; the Edge Client compiles shapes once per package and validates each expanded message (REQ-CLI-035).
package shacl

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/tggo/goRDFlib/shacl"
)

// SHACL namespace and the non-Core vocabulary a conforming shapes graph must not use.
const ns = "http://www.w3.org/ns/shacl#"

// nonCore are the SHACL-SPARQL, SHACL-AF and SHACL-JS predicates rejected by UnsupportedFeatures.
var nonCore = []string{"sparql", "select", "ask", "rule", "condition", "target", "js", "jsFunctionName", "jsLibrary", "expression", "filterShape"}

// Severities of a validation result.
const (
	Violation = "Violation"
	Warning   = "Warning"
	Info      = "Info"
)

// Result is one validation result with its severity, message and location.
type Result struct {
	Severity  string
	Message   string
	FocusNode string
	Path      string
	Value     string
	Shape     string
}

// Shapes is a compiled shapes graph, safe for concurrent validation.
type Shapes struct{ c *shacl.CompiledShapes }

// Compile parses Turtle shapes and compiles them once; ill-formed shapes are an error.
func Compile(turtle []byte) (*Shapes, error) {
	g, err := shacl.LoadTurtleString(string(turtle), "")
	if err != nil {
		return nil, fmt.Errorf("shacl: shapes do not parse: %w", err)
	}
	c, err := shacl.CompileShapes(g, shacl.WithStrictShapes())
	if err != nil {
		return nil, fmt.Errorf("shacl: %w", err)
	}
	return &Shapes{c: c}, nil
}

// ParseTurtle reports whether b is well-formed Turtle.
func ParseTurtle(b []byte) error {
	_, err := shacl.LoadTurtleString(string(b), "")
	return err
}

// UnsupportedFeatures returns, sorted, the SHACL-SPARQL, SHACL-AF and SHACL-JS predicates a shapes graph uses.
func UnsupportedFeatures(turtle []byte) ([]string, error) {
	g, err := shacl.LoadTurtleString(string(turtle), "")
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for _, local := range nonCore {
		pred := shacl.IRI(ns + local)
		if len(g.All(nil, &pred, nil)) > 0 {
			used["sh:"+local] = true
		}
	}
	out := make([]string, 0, len(used))
	for k := range used {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// Validate validates an N-Quads data graph and returns its results; an engine error is returned, never a partial report.
func (s *Shapes) Validate(ctx context.Context, nquads string) ([]Result, error) {
	data, err := shacl.LoadNQuadsString(nquads, "")
	if err != nil {
		return nil, fmt.Errorf("shacl: data graph: %w", err)
	}
	rep, err := s.c.ValidateContext(ctx, data)
	if err != nil {
		return nil, err
	}
	if rep.Err != nil {
		return nil, rep.Err
	}
	if !rep.Conforms && len(rep.Results) == 0 {
		return nil, errors.New("shacl: non-conforming report without results")
	}
	out := make([]Result, 0, len(rep.Results))
	for _, r := range rep.Results {
		out = append(out, Result{
			Severity: strings.TrimPrefix(str(r.ResultSeverity), ns), Message: messages(r), FocusNode: str(r.FocusNode),
			Path: str(r.ResultPath), Value: str(r.Value), Shape: str(r.SourceShape),
		})
	}
	return out, nil
}

// str renders a term, or "" when absent.
func str(t shacl.Term) string {
	if t.IsNone() {
		return ""
	}
	return t.Value()
}

// messages joins the result messages of a result.
func messages(r shacl.ValidationResult) string {
	var ms []string
	for _, m := range r.ResultMessages {
		ms = append(ms, str(m))
	}
	return strings.Join(ms, "; ")
}
