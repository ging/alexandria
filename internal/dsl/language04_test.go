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

// Tests of the language rules introduced by specification 0.4: term prefix, scheme sugar, removed fields and the new evolution table.
// Each test pins one rule with the smallest change to the colors fixture or the demo space.
package dsl

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	catalog "github.com/ging/alexandria/internal/core/codes"
)

// twoPrefixes declares a second namespace next to col.
var twoPrefixes = []string{"  col: https://example.com/ns/colors#\n", "  col: https://example.com/ns/colors#\n  ext: https://example.com/ns/ext#\n"}

// schemeFixture turns the color values into a concept scheme whose members are red and green.
var schemeFixture = []string{
	"      values: [col:red, col:green, col:blue, col:yellow]\n", "      scheme: col:Primary\n",
	"    definition: { en: The colour red (#FF0000). }\n", "    definition: { en: The colour red (#FF0000). }\n    in_scheme: [col:Primary]\n",
	"    definition: { en: The colour green (#00FF00). }\n", "    definition: { en: The colour green (#00FF00). }\n    in_scheme: [col:Primary]\n",
}

// dspVendor returns a vendor store whose DSP copy has the given schema bytes.
func dspVendor(schema string) Vendor {
	return FSVendor{FS: fstest.MapFS{
		"dsp/2025-1/vendor.json":       {Data: []byte(`{"profile":"https://w3id.org/dspace/2025/1","version":"2025-1","artifacts":[{"path":"offer.schema.json","role":"json-schema","media_type":"application/schema+json"}]}`)},
		"dsp/2025-1/offer.schema.json": {Data: []byte(schema)},
	}}
}

// dspBinding is a vendored DSP 2025-1 binding.
const dspBinding = "  - slot: dsp\n    profile: https://w3id.org/dspace/2025/1\n    source: vendored\n    version: \"=2025-1\"\n    obligation: mandatory\n    conformance:\n      - { role: json-schema, applies_to: dsp_message }\n"

// sha returns the hex SHA-256 of a string.
func sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// spaceWith rewrites the demo space binding of the colors profile.
func spaceWith(version, old, repl string) Source {
	sp := space(version, "", "")
	sp.Data = []byte(strings.Replace(string(sp.Data), old, repl, 1))
	return sp
}

// bumpOf compiles next against prev and returns the suggested bump level.
func bumpOf(t *testing.T, prev, next []Source) string {
	t.Helper()
	r := Compile(Options{Previous: prev}, next...)
	if r.Bump == nil {
		t.Fatalf("no bump: %v", r.Findings)
	}
	return r.Bump.Level
}

func TestTermPrefixRequiredWithSeveralNamespaces(t *testing.T) {
	expectErrors(t, Compile(Options{}, colors(t, twoPrefixes...)), CodeTermPrefixRequired)
}

func TestTermPrefixSelectsTheTermNamespace(t *testing.T) {
	src := colors(t, append(twoPrefixes, "  base_url: https://example.com/odrl/profile/colors\n", "  base_url: https://example.com/odrl/profile/colors\n  term_prefix: col\n")...)
	r := Compile(Options{}, src)
	expectErrors(t, r)
	if r.Profiles[0].TermNS != "https://example.com/ns/colors#" {
		t.Fatalf("term namespace %s", r.Profiles[0].TermNS)
	}
}

func TestTermPrefixMustBeDeclared(t *testing.T) {
	src := colors(t, "  base_url: https://example.com/odrl/profile/colors\n", "  base_url: https://example.com/odrl/profile/colors\n  term_prefix: zz\n")
	expectErrors(t, Compile(Options{}, src), CodeTermPrefixRequired)
}

func TestSchemeExpandsToMembersInShapesAndSchema(t *testing.T) {
	r := Compile(Options{}, colors(t, schemeFixture...))
	expectErrors(t, r)
	sh := string(artifact(t, r, "profiles/odrl/colors/1.0.0/shapes.ttl"))
	if !strings.Contains(sh, "sh:in ( col:green col:red )") || strings.Contains(sh, "skos:inScheme") {
		t.Fatalf("shapes.ttl does not expand the scheme:\n%s", sh)
	}
	if !strings.Contains(string(artifact(t, r, "profiles/odrl/colors/1.0.0/schema.json")), `"col:green"`) {
		t.Fatal("schema.json does not enumerate the scheme members")
	}
}

func TestSchemeMembershipIsPublishedInVocab(t *testing.T) {
	vocab := string(artifact(t, Compile(Options{}, colors(t, schemeFixture...)), "profiles/odrl/colors/1.0.0/vocab.ttl"))
	if !strings.Contains(vocab, "skos:inScheme col:Primary") || !strings.Contains(vocab, "a skos:ConceptScheme") {
		t.Fatalf("vocab.ttl lacks scheme membership:\n%s", vocab)
	}
}

func TestSchemeWithoutMembersIsAnError(t *testing.T) {
	src := colors(t, "      values: [col:red, col:green, col:blue, col:yellow]\n", "      scheme: col:Primary\n")
	expectErrors(t, Compile(Options{}, src), CodeSchemeEmpty)
}

func TestInSchemeOnlyOnRightOperands(t *testing.T) {
	src := colors(t, "    included_in: odrl:use\n", "    included_in: odrl:use\n    in_scheme: [col:Primary]\n")
	if got := codes(Compile(Options{}, src), Error); len(got) == 0 || got[0] != CodeSchema {
		t.Fatalf("got %v", got)
	}
}

func TestSchemeMemberAddedIsMinorRemovedIsMajor(t *testing.T) {
	prev := colors(t, schemeFixture...)
	blue := []string{"    definition: { en: The colour blue (#0000FF). }\n", "    definition: { en: The colour blue (#0000FF). }\n    in_scheme: [col:Primary]\n"}
	added := release(t, "1.0.1", append(append([]string{}, schemeFixture...), blue...)...)
	expectErrors(t, Compile(Options{Previous: []Source{prev}}, added), CodeVersionBumpTooLow)
	expectErrors(t, Compile(Options{Previous: []Source{prev}}, release(t, "1.1.0", append(append([]string{}, schemeFixture...), blue...)...)))
	dropGreen := append(append([]string{}, schemeFixture[:4]...), "")
	removed := release(t, "1.1.0", dropGreen[:4]...)
	expectErrors(t, Compile(Options{Previous: []Source{prev}}, removed), CodeVersionBumpTooLow)
}

func TestRemovedFieldsAreRejected(t *testing.T) {
	for name, repl := range map[string][]string{
		"extra_turtle": {"    included_in: odrl:use\n", "    included_in: odrl:use\n    extra_turtle: \"<a> <b> <c> .\"\n"},
		"enforcement":  {"      operators: [eq, neq]\n", "      operators: [eq, neq]\n    enforcement: { cedar_path: context.color }\n"},
	} {
		if got := codes(Compile(Options{}, colors(t, repl...)), Error); len(got) == 0 || got[0] != CodeSchema {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestRemovedGatesAreRejected(t *testing.T) {
	for _, gate := range []string{"pdp_load", "credential_presentation"} {
		sp := spaceWith("1.0.0", "applies_to: dsp_message", "applies_to: "+gate)
		if got := codes(Compile(Options{}, colors(t), sp), Error); len(got) == 0 || got[0] != CodeSchema {
			t.Errorf("%s: got %v", gate, got)
		}
	}
}

func TestConformanceRequiredIsRejected(t *testing.T) {
	sp := spaceWith("1.0.0", "bindings:", "lifecycle:\n  conformance_required: semantic\nbindings:")
	if got := codes(Compile(Options{}, colors(t), sp), Error); len(got) == 0 || got[0] != CodeSchema {
		t.Fatalf("got %v", got)
	}
}

func TestMajorZeroVersionsAreRejected(t *testing.T) {
	if got := codes(Compile(Options{}, release(t, "0.9.0")), Error); len(got) == 0 || got[0] != CodeSchema {
		t.Errorf("profile 0.9.0: got %v", got)
	}
	if got := codes(Compile(Options{}, colors(t), space("0.9.0", "", "")), Error); len(got) == 0 || got[0] != CodeSchema {
		t.Errorf("space 0.9.0: got %v", got)
	}
}

func TestPreReleaseAndBuildVersionsAreAccepted(t *testing.T) {
	expectErrors(t, Compile(Options{}, release(t, "1.1.0-rc.1+build5")))
}

func TestContextIsPublishedWithContextRole(t *testing.T) {
	for _, a := range Compile(Options{}, colors(t)).Artifacts {
		if strings.HasSuffix(a.Path, "context.jsonld") && a.Role != "context" {
			t.Fatalf("context role %s", a.Role)
		}
	}
}

func TestProfProfileLinksAreVersioned(t *testing.T) {
	prof := string(artifact(t, Compile(Options{}, colors(t)), "profiles/odrl/colors/1.0.0/prof.ttl"))
	if !strings.Contains(prof, "<https://example.com/odrl/profile/colors/1.0.0/vocab.ttl>") {
		t.Fatalf("prof.ttl links unversioned artefacts:\n%s", prof)
	}
}

func TestMeaningChangeIsAnError(t *testing.T) {
	next := release(t, "2.0.0", "included_in: odrl:use", "included_in: odrl:transfer")
	expectErrors(t, Compile(Options{Previous: []Source{colors(t)}}, next), CodeTermMeaningChanged)
}

func TestProfileBaseURLChangeIsMajor(t *testing.T) {
	moved := []string{"  base_url: https://example.com/odrl/profile/colors\n", "  base_url: https://example.com/profiles/colors\n"}
	expectErrors(t, Compile(Options{Previous: []Source{colors(t)}}, release(t, "1.1.0", moved...)), CodeVersionBumpTooLow)
	expectErrors(t, Compile(Options{Previous: []Source{colors(t)}}, release(t, "2.0.0", moved...)))
}

func TestObligationLoweredFromMandatoryIsMinor(t *testing.T) {
	prev := []Source{colors(t), space("1.0.0", "", "")}
	next := []Source{colors(t), spaceWith("1.0.0", "obligation: mandatory", "obligation: recommended")}
	if got := bumpOf(t, prev, next); got != "MINOR" {
		t.Fatalf("bump %s", got)
	}
}

func TestObligationRaisedToRecommendedIsMinor(t *testing.T) {
	prev := []Source{colors(t), spaceWith("1.0.0", "obligation: mandatory", "obligation: optional")}
	next := []Source{colors(t), spaceWith("1.0.0", "obligation: mandatory", "obligation: recommended")}
	if got := bumpOf(t, prev, next); got != "MINOR" {
		t.Fatalf("bump %s", got)
	}
}

func TestObligationRaisedToMandatoryIsMajor(t *testing.T) {
	prev := []Source{colors(t), spaceWith("1.0.0", "obligation: mandatory", "obligation: recommended")}
	if got := bumpOf(t, prev, []Source{colors(t), space("1.0.0", "", "")}); got != "MAJOR" {
		t.Fatalf("bump %s", got)
	}
}

func TestSpaceIDCannotChange(t *testing.T) {
	prev := []Source{colors(t), space("1.0.0", "", "")}
	next := spaceWith("1.1.0", "id: https://example.com/spaces/demo/profile", "id: https://example.com/spaces/other/profile")
	expectErrors(t, Compile(Options{Previous: prev}, colors(t), next), CodeSpaceIDChanged)
}

func TestVendoredContentChangedUnderSameVersion(t *testing.T) {
	prev := map[string]string{VendoredPath("dsp", "2025-1", "offer.schema.json"): sha(`{"type":"object"}`)}
	r := Compile(Options{Vendor: dspVendor(`{"type":"array"}`), PreviousDigests: prev}, colors(t), space("1.0.0", "", dspBinding))
	expectErrors(t, r, CodeVendoredChanged)
}

func TestVendoredContentUnchangedPasses(t *testing.T) {
	prev := map[string]string{VendoredPath("dsp", "2025-1", "offer.schema.json"): sha(`{"type":"object"}`)}
	expectErrors(t, Compile(Options{Vendor: dspVendor(`{"type":"object"}`), PreviousDigests: prev}, colors(t), space("1.0.0", "", dspBinding)))
}

func TestLockDigestsRoundTrip(t *testing.T) {
	r := Compile(Options{Vendor: dspVendor(`{"type":"object"}`)}, colors(t), space("1.0.0", "", dspBinding))
	expectErrors(t, r)
	d, err := LockDigests(r.Lock.JSON())
	if err != nil || d[VendoredPath("dsp", "2025-1", "offer.schema.json")] != sha(`{"type":"object"}`) {
		t.Fatalf("digests %v %v", d, err)
	}
}

// dcatVendor returns a vendor store whose DCAT copy has the given shapes.
func dcatVendor(shapes string) Vendor {
	return FSVendor{FS: fstest.MapFS{
		"dcat/3.0.0/vendor.json": {Data: []byte(`{"profile":"https://example.com/dcat","version":"3.0.0","artifacts":[{"path":"shapes.ttl","role":"shacl","media_type":"text/turtle"}]}`)},
		"dcat/3.0.0/shapes.ttl":  {Data: []byte(shapes)},
	}}
}

// dcatBinding is a vendored DCAT binding checked at catalog_entry.
const dcatBinding = "  - slot: dcat\n    profile: https://example.com/dcat\n    source: vendored\n    version: \"=3.0.0\"\n    obligation: mandatory\n    conformance:\n      - { role: shacl, applies_to: catalog_entry }\n"

func TestParityCorpusCoversEverySignature(t *testing.T) {
	r := Compile(Options{}, colors(t))
	names := map[string]bool{}
	for _, c := range ParityCorpus(r.Profiles[0]) {
		names[c.Name] = true
	}
	for _, want := range []string{"minimal offer", "undeclared profile", "unknown action", "signature col:color valid", "signature col:color value", "signature odrl:dateTime operator neq"} {
		if !names[want] {
			t.Errorf("parity corpus lacks %q", want)
		}
	}
}

func TestParityMismatchIsDetected(t *testing.T) {
	r := Compile(Options{}, colors(t))
	schema := artifact(t, r, "profiles/odrl/colors/1.0.0/schema.json")
	if err := checkParity(r.Profiles[0], schema, []byte("@prefix sh: <http://www.w3.org/ns/shacl#> .\n")); err == nil {
		t.Fatal("empty shapes agreed with schema.json")
	}
}

func TestVendoredSparqlShapesAreUnsupported(t *testing.T) {
	shapes := "@prefix sh: <http://www.w3.org/ns/shacl#> .\n<https://example.com/S> a sh:NodeShape ; sh:sparql [ sh:select \"SELECT $this WHERE {}\" ] .\n"
	r := Compile(Options{Vendor: dcatVendor(shapes)}, colors(t), space("1.0.0", "", dcatBinding))
	expectErrors(t, r, CodeShaclUnsupported)
}

func TestVendoredCoreShapesPass(t *testing.T) {
	shapes := "@prefix sh: <http://www.w3.org/ns/shacl#> .\n<https://example.com/S> a sh:NodeShape ; sh:targetClass <https://example.com/C> .\n"
	expectErrors(t, Compile(Options{Vendor: dcatVendor(shapes)}, colors(t), space("1.0.0", "", dcatBinding)))
}

func TestLanguageCodeConstantsMatchTheCatalog(t *testing.T) {
	src, err := os.ReadFile("findings.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^\tCode[A-Za-z]+\s+= "([A-Z_]+)"$`)
	consts := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(string(src), -1) {
		consts[m[1]] = true
		if e, ok := catalog.Lookup(catalog.Code(m[1])); !ok || e.Catalog != catalog.CatalogLanguage {
			t.Errorf("%s is not in the language catalog", m[1])
		}
	}
	for c := range catalog.Of(catalog.CatalogLanguage) {
		if !consts[string(c)] && !strings.HasPrefix(string(c), "LIFECYCLE_") {
			t.Errorf("catalog code %s has no constant in findings.go", c)
		}
	}
}

func TestServedSchemaEqualsEmbedded(t *testing.T) {
	b, err := os.ReadFile("../../spec/schemas/profile-language.schema.json")
	if err != nil || string(b) != string(SchemaJSON()) {
		t.Fatalf("spec/schemas/profile-language.schema.json differs from internal/dsl/schema.json (%v)", err)
	}
}
