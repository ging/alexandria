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

// Package jsonld provides offline JSON-LD 1.1 expansion and RDF conversion with json-gold: the loader only serves the documents it was given.
// Shared by the compiler (artifacts phase) and the client evaluator, so JSON Schema, context checks and SHACL see one expansion (REQ-CLI-010, REQ-SYS-001).
package jsonld

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/piprate/json-gold/ld"
)

// NotInPackage reports a context URL the loader was not given.
type NotInPackage struct{ URL string }

// Error implements error.
func (e *NotInPackage) Error() string { return "context " + e.URL + " is not in the package" }

// Loader is a json-gold DocumentLoader restricted to a fixed set of documents.
type Loader struct{ docs map[string]any }

var _ ld.DocumentLoader = (*Loader)(nil)

// NewLoader returns an empty loader.
func NewLoader() *Loader { return &Loader{docs: map[string]any{}} }

// Add makes the JSON document b available at url.
func (l *Loader) Add(url string, b []byte) error {
	var doc any
	if err := json.Unmarshal(b, &doc); err != nil {
		return fmt.Errorf("jsonld: %s: %w", url, err)
	}
	l.docs[url] = doc
	return nil
}

// LoadDocument serves a known document or fails with NotInPackage.
func (l *Loader) LoadDocument(u string) (*ld.RemoteDocument, error) {
	doc, ok := l.docs[u]
	if !ok {
		return nil, &NotInPackage{URL: u}
	}
	return &ld.RemoteDocument{DocumentURL: u, Document: doc}, nil
}

// Expand expands a JSON-LD document with the loader in JSON-LD 1.1 mode.
func Expand(doc []byte, l *Loader) ([]any, error) {
	var in any
	if err := json.Unmarshal(doc, &in); err != nil {
		return nil, fmt.Errorf("jsonld: %w", err)
	}
	opts := ld.NewJsonLdOptions("")
	opts.DocumentLoader = l
	opts.ProcessingMode = ld.JsonLd_1_1
	return ld.NewJsonLdProcessor().Expand(in, opts)
}

// ToNQuads converts a JSON-LD document to N-Quads with the loader, using the same JSON-LD 1.1 expansion as Expand.
func ToNQuads(doc []byte, l *Loader) (string, error) {
	var in any
	if err := json.Unmarshal(doc, &in); err != nil {
		return "", fmt.Errorf("jsonld: %w", err)
	}
	opts := ld.NewJsonLdOptions("")
	opts.DocumentLoader = l
	opts.ProcessingMode = ld.JsonLd_1_1
	out, err := ld.NewJsonLdProcessor().ToRDF(in, opts)
	if err != nil {
		return "", err
	}
	ds, ok := out.(*ld.RDFDataset)
	if !ok {
		return "", fmt.Errorf("jsonld: unexpected RDF output %T", out)
	}
	dropRelative(ds)
	s, err := (&ld.NQuadRDFSerializer{}).Serialize(ds)
	if err != nil {
		return "", err
	}
	nq, _ := s.(string)
	return nq, nil
}

// absoluteIRI matches an IRI with a scheme; anything else is relative to an unknown base.
var absoluteIRI = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// dropRelative removes quads with a relative IRI, as JSON-LD 1.1 toRdf requires; a term without a context mapping expands to one.
func dropRelative(ds *ld.RDFDataset) {
	for name, quads := range ds.Graphs {
		if name != "@default" && !absoluteIRI.MatchString(name) && !strings.HasPrefix(name, "_:") {
			delete(ds.Graphs, name)
			continue
		}
		kept := quads[:0]
		for _, q := range quads {
			if absoluteNode(q.Subject) && absoluteNode(q.Predicate) && absoluteNode(q.Object) {
				kept = append(kept, q)
			}
		}
		ds.Graphs[name] = kept
	}
}

// absoluteNode reports whether a node is a blank node, an absolute IRI or a literal with an absolute datatype.
func absoluteNode(n ld.Node) bool {
	switch v := n.(type) {
	case ld.IRI:
		return absoluteIRI.MatchString(v.Value)
	case ld.Literal:
		return v.Datatype == "" || absoluteIRI.MatchString(v.Datatype)
	}
	return true
}

// MissingContext returns the URL of a context the loader refused, if that is why expansion failed.
func MissingContext(err error) (string, bool) {
	var n *NotInPackage
	if errors.As(err, &n) {
		return n.URL, true
	}
	return "", false
}
