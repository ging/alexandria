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

// Tests of the SHACL wrapper: Core shapes compile and validate N-Quads with their severities, non-Core features are detected.
// Fixtures are tiny inline shapes and data graphs.
package shacl

import (
	"context"
	"testing"
)

// shapes requires an ex:name on every ex:Person and warns when ex:nick is present.
const shapes = `@prefix sh: <http://www.w3.org/ns/shacl#> .
@prefix ex: <http://example.org/> .
ex:PersonShape a sh:NodeShape ; sh:targetClass ex:Person ;
  sh:property [ sh:path ex:name ; sh:minCount 1 ; sh:message "name required" ] ;
  sh:property [ sh:path ex:nick ; sh:maxCount 0 ; sh:severity sh:Warning ; sh:message "nick is deprecated" ] .
`

// person returns an N-Quads person with optional extra triples.
func person(extra string) string {
	return "<http://example.org/p> <http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <http://example.org/Person> .\n" + extra
}

// mustCompile compiles the fixture shapes.
func mustCompile(t *testing.T) *Shapes {
	t.Helper()
	s, err := Compile([]byte(shapes))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConformingGraphHasNoResults(t *testing.T) {
	rs, err := mustCompile(t).Validate(context.Background(), person(`<http://example.org/p> <http://example.org/name> "Ana" .`+"\n"))
	if err != nil || len(rs) != 0 {
		t.Fatalf("results %v, err %v", rs, err)
	}
}

func TestViolationKeepsSeverityAndMessage(t *testing.T) {
	rs, err := mustCompile(t).Validate(context.Background(), person(""))
	if err != nil || len(rs) != 1 || rs[0].Severity != Violation || rs[0].Message != "name required" {
		t.Fatalf("results %+v, err %v", rs, err)
	}
}

func TestWarningSeverityIsReported(t *testing.T) {
	data := person(`<http://example.org/p> <http://example.org/name> "Ana" .` + "\n" + `<http://example.org/p> <http://example.org/nick> "A" .` + "\n")
	rs, err := mustCompile(t).Validate(context.Background(), data)
	if err != nil || len(rs) != 1 || rs[0].Severity != Warning {
		t.Fatalf("results %+v, err %v", rs, err)
	}
}

func TestBrokenTurtleDoesNotCompile(t *testing.T) {
	if _, err := Compile([]byte("ex:a ex:b")); err == nil {
		t.Fatal("broken Turtle compiled")
	}
}

func TestSparqlConstraintIsUnsupported(t *testing.T) {
	got, err := UnsupportedFeatures([]byte(`@prefix sh: <http://www.w3.org/ns/shacl#> .
<http://example.org/S> a sh:NodeShape ; sh:sparql [ sh:select "SELECT $this WHERE {}" ] .`))
	if err != nil || len(got) != 2 || got[0] != "sh:select" || got[1] != "sh:sparql" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestCoreShapesHaveNoUnsupportedFeatures(t *testing.T) {
	if got, err := UnsupportedFeatures([]byte(shapes)); err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
