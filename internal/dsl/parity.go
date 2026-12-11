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

// Package dsl generates the parity corpus of a profile: compact offers per signature that schema.json and shapes.ttl must judge alike.
// The artifacts phase runs both artefacts over each example and reports PARITY_MISMATCH when their verdicts differ.
package dsl

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ging/alexandria/internal/core/jsonld"
	"github.com/ging/alexandria/internal/core/schemas"
	"github.com/ging/alexandria/internal/core/shacl"
)

// odrlContext is a minimal offline stand-in for the ODRL 2.2 compact terms that DSP messages use.
var odrlContext = map[string]any{
	"odrl": Reserved["odrl"], "xsd": Reserved["xsd"], "Offer": "odrl:Offer",
	"profile":               map[string]any{"@id": "odrl:profile", "@type": "@id"},
	"target":                map[string]any{"@id": "odrl:target", "@type": "@id"},
	"permission":            map[string]any{"@id": "odrl:permission", "@type": "@id"},
	"prohibition":           map[string]any{"@id": "odrl:prohibition", "@type": "@id"},
	"obligation":            map[string]any{"@id": "odrl:obligation", "@type": "@id"},
	"duty":                  map[string]any{"@id": "odrl:duty", "@type": "@id"},
	"action":                map[string]any{"@id": "odrl:action", "@type": "@vocab"},
	"constraint":            map[string]any{"@id": "odrl:constraint", "@type": "@id"},
	"leftOperand":           map[string]any{"@id": "odrl:leftOperand", "@type": "@vocab"},
	"operator":              map[string]any{"@id": "odrl:operator", "@type": "@vocab"},
	"rightOperand":          "odrl:rightOperand",
	"rightOperandReference": map[string]any{"@id": "odrl:rightOperandReference", "@type": "@id"},
	"and":                   map[string]any{"@id": "odrl:and", "@type": "@id"},
	"or":                    map[string]any{"@id": "odrl:or", "@type": "@id"},
}

// samples are valid lexical forms per datatype, used to build valid typed right operands.
var samples = map[string]string{
	"xsd:integer": "5", "xsd:decimal": "1.5", "xsd:double": "1.5E0", "xsd:float": "1.5", "xsd:boolean": "true",
	"xsd:date": "2026-01-01", "xsd:dateTime": "2026-01-01T00:00:00Z", "xsd:time": "10:00:00", "xsd:duration": "P1D",
	"xsd:anyURI": "https://example.org/x", "xsd:string": "x",
}

// ParityCase is one example with the verdict both artefacts must give.
type ParityCase struct {
	Name  string
	Doc   map[string]any
	Valid bool
}

// ParityCorpus returns the examples of a profile: a minimal valid offer, an undeclared profile and, per signature, valid and invalid constraints.
func ParityCorpus(ix *Index) []ParityCase {
	action := firstAction(ix)
	offer := func(perm map[string]any, declare bool) map[string]any {
		o := map[string]any{"@type": "Offer", "@id": "urn:uuid:parity", "target": "urn:uuid:asset", "permission": []any{perm}}
		if declare {
			o["profile"] = ix.P.Profile.ID
		}
		return o
	}
	base := map[string]any{"action": action}
	out := []ParityCase{{"minimal offer", offer(base, true), true}, {"undeclared profile", offer(base, false), false}}
	if ix.P.Rules.ActionsClosed() {
		out = append(out, ParityCase{"unknown action", offer(map[string]any{"action": "https://example.org/unknown-action"}, true), false})
	}
	for _, e := range ix.Signed() {
		if e.Status == "retired" {
			continue
		}
		s := e.Signature
		op := s.Operators[0]
		ok := map[string]any{"leftOperand": e.IRI, "operator": operatorIRI(ix, op), "rightOperand": validValue(ix, s)}
		out = append(out, ParityCase{"signature " + e.CURIE + " valid", offer(map[string]any{"action": action, "constraint": []any{ok}}, true), true})
		if bad, found := foreignOperator(s); found {
			c := map[string]any{"leftOperand": e.IRI, "operator": Reserved["odrl"] + bad, "rightOperand": validValue(ix, s)}
			out = append(out, ParityCase{"signature " + e.CURIE + " operator " + bad, offer(map[string]any{"action": action, "constraint": []any{c}}, true), false})
		}
		if v, constrained := invalidValue(ix, s); constrained {
			c := map[string]any{"leftOperand": e.IRI, "operator": operatorIRI(ix, op), "rightOperand": v}
			out = append(out, ParityCase{"signature " + e.CURIE + " value", offer(map[string]any{"action": action, "constraint": []any{c}}, true), false})
		}
	}
	return out
}

// firstAction returns the IRI of an action the profile admits: its first active action, or odrl:use.
func firstAction(ix *Index) string {
	for _, e := range ix.OfKind("action", true) {
		if e.Status == "active" {
			return e.IRI
		}
	}
	return Reserved["odrl"] + "use"
}

// validValue returns a right operand the signature accepts.
func validValue(ix *Index, s *Signature) any {
	values := ix.Values(s)
	if s.Kind() == "iri" {
		if len(values) > 0 {
			iri, _ := ix.Expand(values[0])
			return map[string]any{"@id": iri}
		}
		return map[string]any{"@id": "urn:example:value"}
	}
	v, ok := samples[s.Datatype]
	if !ok {
		v = "x"
	}
	if len(values) > 0 {
		v = values[0]
	}
	if s.Datatype == "" || s.Datatype == "xsd:string" {
		return v
	}
	return map[string]any{"@value": v, "@type": s.Datatype}
}

// invalidValue returns a right operand the signature rejects, when the signature constrains values at all.
func invalidValue(ix *Index, s *Signature) (any, bool) {
	switch {
	case s.Kind() == "iri" && len(ix.Values(s)) > 0:
		return map[string]any{"@id": "urn:example:not-allowed"}, true
	case s.Kind() == "iri":
		return "not-an-iri", true
	case len(ix.Values(s)) > 0:
		return "zz-not-listed", true
	case lexicalForms[s.Datatype] != "" && s.Datatype != "xsd:string" && s.Datatype != "xsd:anyURI":
		return "not-a-value", true
	}
	return nil, false
}

// foreignOperator returns an ODRL operator the signature does not admit and that keeps the value form valid.
func foreignOperator(s *Signature) (string, bool) {
	have := map[string]bool{}
	for _, o := range s.Operators {
		have[o] = true
	}
	for _, o := range []string{"eq", "neq", "lt", "gt", "lteq", "gteq"} {
		if !have[o] {
			return o, true
		}
	}
	return "", false
}

// checkParity runs every parity example through schema.json and shapes.ttl and reports the examples on which they disagree.
func checkParity(ix *Index, schema, shapes []byte) error {
	sch, err := schemas.Compile(schema)
	if err != nil {
		return err
	}
	sh, err := shacl.Compile(shapes)
	if err != nil {
		return err
	}
	var ctx map[string]any
	if err := json.Unmarshal(emitContext(ix), &ctx); err != nil {
		return err
	}
	for _, c := range ParityCorpus(ix) {
		compact, _ := json.Marshal(c.Doc)
		schemaOK := sch.Validate(compact) == nil
		withCtx := map[string]any{"@context": []any{odrlContext, ctx["@context"]}}
		for k, v := range c.Doc {
			withCtx[k] = v
		}
		doc, _ := json.Marshal(withCtx)
		nq, err := jsonld.ToNQuads(doc, jsonld.NewLoader())
		if err != nil {
			return fmt.Errorf("parity example %q does not expand: %w", c.Name, err)
		}
		results, err := sh.Validate(context.Background(), nq)
		if err != nil {
			return err
		}
		shaclOK := true
		for _, r := range results {
			if r.Severity == shacl.Violation {
				shaclOK = false
			}
		}
		if schemaOK != c.Valid || shaclOK != c.Valid {
			return fmt.Errorf("parity example %q: expected valid=%v, schema.json says %v, shapes.ttl says %v", c.Name, c.Valid, schemaOK, shaclOK)
		}
	}
	return nil
}
