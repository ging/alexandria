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

// Tests of the Edge Client evaluator: offline context resolution, SHACL execution with severities and the operator rollout modes.
// Fixtures are an in-memory package whose odrl slot carries one context and one shapes file (REQ-CLI-010, REQ-CLI-035).
package evaluator

import (
	"testing"

	"github.com/ging/alexandria/internal/client/domain"
	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/ni"
	"github.com/ging/alexandria/internal/core/pkgv"
)

// ctxURL is the context URL the package declares.
const ctxURL = "https://example.org/ctx.jsonld"

// ctxDoc maps the compact terms of the test messages.
const ctxDoc = `{"@context":{"ex":"http://example.org/","Offer":"ex:Offer","name":"ex:name","nick":"ex:nick","inner":{"@id":"ex:inner","@type":"@id"}}}`

// shapes requires ex:name on every ex:Offer and warns on ex:nick.
const shapes = `@prefix sh: <http://www.w3.org/ns/shacl#> .
@prefix ex: <http://example.org/> .
ex:S a sh:NodeShape ; sh:targetClass ex:Offer ;
  sh:property [ sh:path ex:name ; sh:minCount 1 ; sh:message "name required" ] ;
  sh:property [ sh:path ex:nick ; sh:maxCount 0 ; sh:severity sh:Warning ; sh:message "nick is deprecated" ] .
`

// pkg is a package with a mandatory odrl slot at policy_intake carrying the context and the shapes.
func pkg(obligation string) *pkgv.Package {
	return &pkgv.Package{
		Digest: ni.Digest("ni:///sha-256;test-" + obligation),
		Slots:  []pkgv.Slot{{Slot: "odrl", Obligation: obligation, AppliesTo: []string{"policy_intake"}}},
		Manifest: pkgv.Manifest{Files: []pkgv.File{
			{Path: "shapes.ttl", Role: "shacl", Slot: "odrl", AppliesTo: []string{"policy_intake"}},
			{Path: "ctx.jsonld", Role: "context", Slot: "odrl", URL: ctxURL},
		}},
		Raw: pkgv.Files{Content: map[string][]byte{"shapes.ttl": []byte(shapes), "ctx.jsonld": []byte(ctxDoc)}},
	}
}

// run evaluates a message at policy_intake with a rollout mode against a mandatory slot.
func run(mode, msg string) domain.EvalResult {
	e := &Evaluator{Shacl: mode}
	return e.Evaluate(domain.Message{Root: []byte(msg), Selected: []byte(msg)}, domain.GatePolicy, pkg("mandatory"))
}

// offer builds a message typed ex:Offer with extra members.
func offer(extra string) string {
	return `{"@context":"` + ctxURL + `","@id":"urn:o","@type":"Offer"` + extra + `}`
}

func TestConformingMessagePasses(t *testing.T) {
	if r := run(ShaclEnforce, offer(`,"name":"x"`)); !r.Pass || len(r.Findings) != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestT_CLI_035_ShaclViolationFailsMandatorySlot(t *testing.T) {
	r := run(ShaclEnforce, offer(""))
	if r.Pass || len(r.Findings) != 1 || r.Findings[0].Source != "shacl" || r.Findings[0].Severity != "Violation" {
		t.Fatalf("got %+v", r)
	}
}

func TestT_CLI_035_ShaclWarningKeepsPassAndFlagsWarnings(t *testing.T) {
	r := run(ShaclEnforce, offer(`,"name":"x","nick":"y"`))
	if !r.Pass || !r.ShaclWarnings {
		t.Fatalf("got %+v", r)
	}
}

func TestWarnModeDowngradesViolations(t *testing.T) {
	r := run(ShaclWarn, offer(""))
	if !r.Pass || !r.ShaclWarnings {
		t.Fatalf("got %+v", r)
	}
}

func TestOffModeSkipsShacl(t *testing.T) {
	if r := run(ShaclOff, offer("")); !r.Pass || len(r.Findings) != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestT_CLI_010_NestedUndeclaredContextIsNotInPackage(t *testing.T) {
	r := run(ShaclEnforce, offer(`,"name":"x","inner":{"@context":"https://evil.example/ctx.jsonld","@id":"urn:i"}`))
	if r.Pass || len(r.Findings) != 1 || r.Findings[0].Code != codes.ContextNotInPackage {
		t.Fatalf("got %+v", r)
	}
}

func TestT_CLI_035_BrokenShapesFailClosed(t *testing.T) {
	p := pkg("mandatory")
	p.Raw.Content["shapes.ttl"] = []byte("ex:a ex:b")
	msg := offer(`,"name":"x"`)
	r := (&Evaluator{}).Evaluate(domain.Message{Root: []byte(msg), Selected: []byte(msg)}, domain.GatePolicy, p)
	if r.Pass {
		t.Fatalf("broken shapes passed: %+v", r)
	}
}

func TestRecommendedSlotViolationIsReported(t *testing.T) {
	msg := offer("")
	r := (&Evaluator{}).Evaluate(domain.Message{Root: []byte(msg), Selected: []byte(msg)}, domain.GatePolicy, pkg("recommended"))
	if !r.Pass || !r.RecommendedViolations {
		t.Fatalf("got %+v", r)
	}
}

func TestT_CLI_035_MessageWithoutContextDropsRelativeTerms(t *testing.T) {
	if r := run(ShaclEnforce, `{"@id":"urn:m","@type":"ContractRequestMessage","action":"use"}`); !r.Pass || len(r.Findings) != 0 {
		t.Fatalf("a message without @context failed on relative IRIs: %+v", r)
	}
}
