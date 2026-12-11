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

// Package dsl provides the emitters of prof.ttl and spec.html for a profile.
// The PROF manifest lists every generated artefact with its role and media type.
package dsl

import (
	"fmt"
	"html"
	"strings"
)

// profRole is the namespace of the PROF resource roles.
const profRole = "http://www.w3.org/ns/dx/prof/role/"

// artefactSpec describes one profile artefact for prof.ttl.
type artefactSpec struct {
	file, frag, role, mediaType, conformsTo string
}

// profileArtefacts lists the artefacts of a profile for prof.ttl.
func profileArtefacts() []artefactSpec {
	return []artefactSpec{
		{"spec.html", "spec", profRole + "specification", "text/html", ""},
		{"vocab.ttl", "vocab", profRole + "vocabulary", "text/turtle", "http://www.w3.org/2002/07/owl"},
		{"shapes.ttl", "shapes", profRole + "validation", "text/turtle", "https://www.w3.org/TR/shacl/"},
		{"schema.json", "jsonschema", profRole + "validation", "application/schema+json", "https://json-schema.org/draft/2020-12/schema"},
		{"context.jsonld", "context", profRole + "mapping", "application/ld+json", "https://www.w3.org/TR/json-ld11/"},
	}
}

// emitProf renders the PROF manifest of a profile; artefact links carry the profile version because their content changes between versions.
func emitProf(ix *Index) []byte {
	m := ix.P.Profile
	base := strings.TrimRight(m.BaseURL, "/") + "/" + m.Version + "/"
	t := newTurtle(map[string]string{
		"prof": "http://www.w3.org/ns/dx/prof/", "role": profRole,
		"dct": Reserved["dct"], "owl": Reserved["owl"], "xsd": Reserved["xsd"], "r": base,
	})
	core := "http://www.w3.org/ns/odrl/2/core"
	t.subject("<"+core+">", p("a", "dct:Standard"), p("dct:title", lit("ODRL Core Profile 2.2")))
	var res []string
	for _, a := range profileArtefacts() {
		res = append(res, t.ref(base+a.frag))
	}
	t.subject("<"+m.ID+">",
		p("a", "prof:Profile"),
		p("dct:title", langLits(m.Title)...),
		p("dct:description", langLits(m.Description)...),
		p("prof:isProfileOf", "<"+core+">"),
		p("prof:hasToken", lit(ix.Token())),
		p("owl:versionInfo", lit(m.Version)),
		p("dct:publisher", lit(m.Publisher)),
		p("dct:license", "<"+m.License+">"),
		p("prof:hasResource", res...))
	for _, a := range profileArtefacts() {
		pairs := [][2]any{
			p("a", "prof:ResourceDescriptor"), p("prof:hasRole", t.ref(a.role)),
			p("prof:hasArtifact", "<"+base+a.file+">"),
			p("dct:format", "<https://www.iana.org/assignments/media-types/"+a.mediaType+">"),
		}
		if a.conformsTo != "" {
			pairs = append(pairs, p("dct:conformsTo", "<"+a.conformsTo+">"))
		}
		t.subject(t.ref(base+a.frag), pairs...)
	}
	return t.bytes()
}

// emitSpec renders a human-readable specification of a profile.
func emitSpec(ix *Index) []byte {
	m := ix.P.Profile
	var b strings.Builder
	esc := html.EscapeString
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><title>%s %s</title></head><body>\n", esc(m.Title["en"]), esc(m.Version))
	fmt.Fprintf(&b, "<h1>%s</h1>\n<p><code>%s</code> version %s, published by %s under <a href=\"%s\">%s</a>.</p>\n",
		esc(m.Title["en"]), esc(m.ID), esc(m.Version), esc(m.Publisher), esc(m.License), esc(m.License))
	if d := m.Description["en"]; d != "" {
		fmt.Fprintf(&b, "<p>%s</p>\n", esc(d))
	}
	fmt.Fprintf(&b, "<p>Actions: %s. Left operands: %s.</p>\n", closure(ix.P.Rules.ActionsClosed()), closure(ix.P.Rules.LeftOperandsClosed()))
	b.WriteString("<h2>Terms</h2>\n<table><tr><th>Term</th><th>Kind</th><th>Status</th><th>Label</th><th>Definition</th></tr>\n")
	for _, e := range sortedEntries(ix.Entries) {
		label, def := "", "adopted"
		if e.Created != nil {
			label, def = e.Created.Label["en"], e.Created.Definition["en"]
		}
		fmt.Fprintf(&b, "<tr><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", esc(e.CURIE), esc(e.Kind), esc(e.Status), esc(label), esc(def))
	}
	b.WriteString("</table>\n<h2>Signatures</h2>\n<table><tr><th>Left operand</th><th>Operators</th><th>Right operand</th><th>References</th></tr>\n")
	for _, e := range ix.Signed() {
		s := e.Signature
		ro := s.Kind()
		if s.Datatype != "" {
			ro += " " + s.Datatype
		}
		if s.Scheme != "" {
			ro += " in scheme " + s.Scheme
		}
		if vs := ix.Values(s); len(vs) > 0 {
			ro += " in {" + strings.Join(vs, ", ") + "}"
		}
		fmt.Fprintf(&b, "<tr><td><code>%s</code></td><td>%s</td><td>%s</td><td>%v</td></tr>\n", esc(e.CURIE), esc(strings.Join(s.Operators, ", ")), esc(ro), s.AllowReference)
	}
	b.WriteString("</table>\n</body></html>\n")
	return []byte(b.String())
}

// closure names a closure policy.
func closure(closed bool) string {
	if closed {
		return "closed"
	}
	return "open"
}
