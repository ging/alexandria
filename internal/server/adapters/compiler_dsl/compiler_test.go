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

// Tests the language compiler adapter on the F6 YAML drafts: both releases publish, manifests validate and evolution is enforced.
// Fixtures: conformance/f6/drafts and a testkit hub using compiler_dsl (REQ-HUB-001, REQ-HUB-034, REQ-HUB-036).
package compiler_dsl_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/pkgv"
	"github.com/ging/alexandria/internal/core/schemas"
	"github.com/ging/alexandria/internal/core/vc"
	"github.com/ging/alexandria/internal/server/adapters/compiler_dsl"
	"github.com/ging/alexandria/internal/server/app"
	"github.com/ging/alexandria/internal/testkit"
)

// draft reads a YAML bundle of the F6 scenario.
func draft(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../../conformance/f6/drafts/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// hub publishes the YAML F6 releases at their F6 instants.
func hub(t *testing.T) *testkit.Server {
	t.Helper()
	s := testkit.NewServerWith(t, "2026-09-01T10:00:00Z", compiler_dsl.Compiler{})
	s.Publish(t, "2026-09-01T10:00:00Z", draft(t, "v1.0.0.yaml"), app.ApproveOptions{})
	s.Publish(t, "2026-10-01T10:00:00Z", draft(t, "v2.0.0.yaml"), app.ApproveOptions{})
	return s
}

// manifest returns the signed manifest of a version.
func manifest(t *testing.T, s *testkit.Server, v string) []byte {
	t.Helper()
	raw, err := s.Hub.Listing.Record(testkit.NS, v)
	if err != nil {
		t.Fatal(err)
	}
	var rec vc.Credential[lifecycle.Record]
	_ = json.Unmarshal(raw, &rec)
	m, err := s.Hub.Publication.Manifest(rec.Subject.Manifest.Segment())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestYAMLReleasesHaveBreakingClass(t *testing.T) {
	s := hub(t)
	raw, _ := s.Hub.Listing.Record(testkit.NS, "2.0.0")
	var rec vc.Credential[lifecycle.Record]
	_ = json.Unmarshal(raw, &rec)
	if rec.Subject.Class != lifecycle.Breaking {
		t.Fatalf("class %s", rec.Subject.Class)
	}
}

func TestT_HUB_036_ManifestValidatesAndCarriesSlots(t *testing.T) {
	m := manifest(t, hub(t), "1.0.0")
	if err := schemas.Validate(schemas.Manifest, m); err != nil {
		t.Fatal(err)
	}
	c, _ := pkgv.Parse(m)
	if len(c.Subject.Slots) != 1 || c.Subject.Slots[0].Slot != "odrl" || len(c.Subject.Profiles) == 0 {
		t.Fatalf("slots %+v profiles %v", c.Subject.Slots, c.Subject.Profiles)
	}
}

func TestDraftWithoutSpaceIsRejected(t *testing.T) {
	s := testkit.NewServerWith(t, "2026-09-01T10:00:00Z", compiler_dsl.Compiler{})
	_, err := s.Hub.Authoring.CreateDraft(testkit.Sergio, testkit.NS, []byte("kind: OdrlProfile\n"))
	var f app.Findings
	if !errors.As(err, &f) || len(f) == 0 {
		t.Fatalf("got %v", err)
	}
}

func TestSlotsListEachGateOnce(t *testing.T) {
	doc := bytes.Replace(draft(t, "v1.0.0.yaml"), []byte("      - { role: json-schema, applies_to: policy_intake }"),
		[]byte("      - { role: json-schema, applies_to: policy_intake }\n      - { role: shacl, applies_to: policy_intake }"), 1)
	c, err := compiler_dsl.Compiler{}.Compile(doc, app.CompileContext{})
	if err != nil {
		t.Fatal(err)
	}
	slots := c.Slots
	if len(slots) != 1 {
		t.Fatalf("slots %+v", slots)
	}
	if got := slots[0].AppliesTo; len(got) != 1 || got[0] != "policy_intake" {
		t.Fatalf("applies_to %v", got)
	}
}

// TestCompilerAppliesServerLifecycleDefaults verifies that server lifecycle defaults fill an absent space lifecycle.
func TestCompilerAppliesServerLifecycleDefaults(t *testing.T) {
	defs := lifecycle.Defaults()
	defs.GraceWindow *= 2
	c, err := compiler_dsl.Compiler{Defaults: defs}.Compile(draft(t, "v1.0.0.yaml"), app.CompileContext{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Params.GraceWindow != defs.GraceWindow {
		t.Fatalf("got grace_window %v, want %v", c.Params.GraceWindow, defs.GraceWindow)
	}
}

// TestValidateReportsSuggestedBumpOnStaleDraft verifies Authoring.Validate exposes suggested_version and required_bump.
func TestT_HUB_035_ValidateReportsSuggestedBumpOnStaleDraft(t *testing.T) {
	s := testkit.NewServerWith(t, "2026-09-01T10:00:00Z", compiler_dsl.Compiler{})
	v1 := draft(t, "v1.0.0.yaml")
	s.Publish(t, "2026-09-01T10:00:00Z", v1, app.ApproveOptions{})
	edited := bytes.Replace(v1, []byte("definition: { en: To access the asset. }"), []byte("definition: { en: To access the asset. }\n  - id: readExtra\n    kind: action\n    included_in: odrl:use\n    label: { en: Read Extra }\n    definition: { en: Extra action. }"), 1)
	d, err := s.Hub.Authoring.CreateDraft(testkit.Sergio, testkit.NS, edited)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := s.Hub.Authoring.Validate(testkit.Sergio, testkit.NS, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Valid || rep.SuggestedVersion != "1.1.0" || rep.RequiredBump != "MINOR" {
		t.Fatalf("unexpected report: %+v", rep)
	}
}

// TestSpaceBaseURLOffHubIsAccepted verifies that a space published under another origin keeps its own base_url.
func TestSpaceBaseURLOffHubIsAccepted(t *testing.T) {
	ctx := app.CompileContext{Pub: testkit.Base + "/pub/demo"}
	if f := (compiler_dsl.Compiler{}).Validate(draft(t, "v1.0.0.yaml"), 3, ctx); len(f) > 0 {
		t.Fatalf("unexpected findings: %v", f)
	}
}

// TestSpaceBaseURLWithTrailingSlashIsAccepted verifies that the /pub root matches with or without a trailing slash.
func TestSpaceBaseURLWithTrailingSlashIsAccepted(t *testing.T) {
	doc := bytes.Replace(draft(t, "v1.0.0.yaml"), []byte("base_url: https://example.com/spaces/demo"), []byte("base_url: "+testkit.Base+"/pub/demo/"), 1)
	if f := (compiler_dsl.Compiler{}).Validate(doc, 3, app.CompileContext{Pub: testkit.Base + "/pub/demo"}); len(f) > 0 {
		t.Fatalf("unexpected findings: %v", f)
	}
}

// TestSpaceBaseURLOfOtherNamespaceReportsLine verifies the mismatch finding points at /space/base_url.
func TestT_HUB_034_SpaceBaseURLOfOtherNamespaceReportsLine(t *testing.T) {
	doc := bytes.Replace(draft(t, "v1.0.0.yaml"), []byte("base_url: https://example.com/spaces/demo"), []byte("base_url: "+testkit.Base+"/pub/other"), 1)
	f := (compiler_dsl.Compiler{}).Validate(doc, 3, app.CompileContext{Pub: testkit.Base + "/pub/demo"})
	if len(f) != 1 || f[0].Code != codes.SpaceBaseURLMismatch || f[0].Path != "/space/base_url" || f[0].Line == 0 {
		t.Fatalf("got %+v", f)
	}
}

// TestProfileBaseURLOnHubMustBeTheProfileRoute verifies hub.profile-base-url on the hub origin.
func TestT_HUB_034_ProfileBaseURLOnHubMustBeTheProfileRoute(t *testing.T) {
	ctx := app.CompileContext{Pub: testkit.Base + "/pub/demo"}
	bad := bytes.Replace(draft(t, "v1.0.0.yaml"), []byte("base_url: https://example.com/odrl/profile/f6"), []byte("base_url: "+testkit.Base+"/odrl/profile/f6"), 1)
	if f := (compiler_dsl.Compiler{}).Validate(bad, 3, ctx); len(f) != 1 || f[0].Code != codes.ProfileBaseURLMismatch || f[0].Line == 0 {
		t.Fatalf("got %+v", f)
	}
	good := bytes.Replace(draft(t, "v1.0.0.yaml"), []byte("base_url: https://example.com/odrl/profile/f6"), []byte("base_url: "+testkit.Base+"/pub/demo/profiles/odrl/f6"), 1)
	if f := (compiler_dsl.Compiler{}).Validate(good, 3, ctx); len(f) > 0 {
		t.Fatalf("unexpected findings: %v", f)
	}
}
