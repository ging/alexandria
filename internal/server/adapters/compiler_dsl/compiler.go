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

// Package compiler_dsl is the ProfileCompiler adapter over the alexandria.profiles/v1 language: a draft is a YAML stream with one SpaceProfile and its OdrlProfiles.
// It maps language artefacts to manifest files and slots, and enforces the hub URL layout of space and profile base URLs (REQ-HUB-001, REQ-HUB-034, REQ-HUB-036).
package compiler_dsl

import (
	"errors"
	"net/url"
	"sort"
	"strings"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/ni"
	"github.com/ging/alexandria/internal/core/pkgv"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/dsl"
	"github.com/ging/alexandria/internal/server/app"
	"github.com/ging/alexandria/internal/server/domain"
)

// SourceName is the package path of the draft source.
const SourceName = "sources/draft.yaml"

// manifestRoles are the roles of the manifest file enum; any other language role is published as "other".
var manifestRoles = map[string]bool{pkgv.RoleJSONSchema: true, pkgv.RoleSHACL: true, pkgv.RoleContext: true}

// Compiler compiles YAML drafts; Vendor resolves vendored bindings and Defaults supply base lifecycle parameters.
type Compiler struct {
	Vendor   dsl.Vendor
	Defaults lifecycle.Params
}

var (
	_ app.ProfileCompiler = Compiler{}
	_ app.BumpSuggester   = Compiler{}
)

// SuggestBump returns the minimum next SemVer version required relative to the previous release, or nil when none applies.
func (c Compiler) SuggestBump(doc []byte, ctx app.CompileContext) *app.BumpSuggestion {
	r := dsl.Compile(c.options(ctx), dsl.Source{Name: "draft.yaml", Data: doc})
	if r.Bump == nil || r.Bump.SuggestedVersion == "" {
		return nil
	}
	return &app.BumpSuggestion{Level: r.Bump.Level, SuggestedVersion: r.Bump.SuggestedVersion, Reasons: r.Bump.Reasons}
}

// options builds the language options for a hub context.
func (c Compiler) options(ctx app.CompileContext) dsl.Options {
	opt := dsl.Options{Vendor: c.Vendor, Defaults: c.Defaults, PreviousDigests: ctx.PreviousDigests}
	if len(ctx.Previous) > 0 {
		opt.Previous = []dsl.Source{{Name: "previous.yaml", Data: ctx.Previous}}
	}
	return opt
}

// Validate runs the syntax, structure and resolution phases, or all phases when level is 5, and the hub layout checks.
func (c Compiler) Validate(doc []byte, level int, ctx app.CompileContext) []*codes.Error {
	r := dsl.Compile(c.options(ctx), dsl.Source{Name: "draft.yaml", Data: doc})
	var out []*codes.Error
	for _, f := range r.Findings.Errors().Sorted() {
		if level < 5 && (f.Phase == dsl.PhaseEvolution || f.Phase == dsl.PhaseArtifacts) {
			continue
		}
		out = append(out, &codes.Error{Code: codes.Code(f.Code), Path: f.Path, Line: f.Line, Detail: f.Document + ": " + f.Message})
	}
	if len(out) > 0 {
		return out
	}
	if r.Space == nil {
		return []*codes.Error{{Code: codes.BundleWithoutSpace, Detail: "a draft is a YAML stream with exactly one SpaceProfile and the OdrlProfiles it binds"}}
	}
	if errs := checkBaseURLs(r, ctx.Pub); len(errs) > 0 {
		return errs
	}
	sp := r.Space.Space.Space
	if v, err := semver.Parse(sp.Version); level >= 5 && err == nil {
		if _, ok := lifecycle.ClassOf(v, ctx.Latest); !ok {
			return []*codes.Error{{Code: dsl.CodeVersionBumpTooLow, Path: "/space/version", Line: r.Space.Line("/space/version"), Detail: "space version " + sp.Version + " is not greater than the latest release " + ctx.Latest.String()}}
		}
	}
	return nil
}

// Compile produces the package files and manifest entries, the slots of the manifest and the compiled profile IRIs.
func (c Compiler) Compile(doc []byte, ctx app.CompileContext) (domain.Compiled, error) {
	r := dsl.Compile(c.options(ctx), dsl.Source{Name: "draft.yaml", Data: doc})
	if !r.OK() || r.Space == nil {
		return domain.Compiled{}, errors.New("compiler_dsl: draft does not compile")
	}
	v, err := semver.Parse(r.Space.Space.Space.Version)
	if err != nil {
		return domain.Compiled{}, err
	}
	class, ok := lifecycle.ClassOf(v, ctx.Latest)
	if !ok {
		return domain.Compiled{}, errors.New("compiler_dsl: space version does not increase")
	}
	files := map[string][]byte{SourceName: doc}
	entries := []pkgv.File{{Path: SourceName, MediaType: "application/yaml", Digest: ni.Sum(doc), Role: pkgv.RoleOther}}
	for _, a := range r.Artifacts {
		role := a.Role
		if !manifestRoles[role] {
			role = pkgv.RoleOther
		}
		files[a.Path] = a.Bytes
		entries = append(entries, pkgv.File{Path: a.Path, MediaType: a.MediaType, Digest: ni.Sum(a.Bytes), Role: role, Slot: a.Slot, AppliesTo: nonEmpty(a.AppliesTo), URL: a.URL})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	params := r.Lock.Lifecycle
	if params.Degraded == nil {
		params.Degraded = map[string]string{}
	}
	return domain.Compiled{Version: v, Class: class, Params: params, Profiles: profilesOf(r), Slots: slotsOf(r), Entries: entries, Files: files}, nil
}

// slotsOf returns one manifest slot per binding, ordered by slot, with its sorted gates.
func slotsOf(r *dsl.Result) []pkgv.Slot {
	out := make([]pkgv.Slot, 0, len(r.Bindings))
	for _, b := range r.Bindings {
		gates := []string{}
		for _, cf := range b.Binding.Conformance {
			gates = append(gates, cf.AppliesTo)
		}
		sort.Strings(gates)
		out = append(out, pkgv.Slot{Slot: b.Binding.Slot, Obligation: b.Binding.Obligation, AppliesTo: dedupe(gates)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

// profilesOf returns the profile IRIs a policy may declare: each bound profile id and, for compiled ones, its versioned IRI.
func profilesOf(r *dsl.Result) []string {
	var out []string
	for _, ps := range r.Lock.Profiles {
		out = append(out, ps...)
	}
	sort.Strings(out)
	return dedupe(out)
}

// checkBaseURLs applies the hub layout to base URLs on the hub origin: the space at pub, each profile at pub/profiles/odrl/{token}.
func checkBaseURLs(r *dsl.Result, pub string) []*codes.Error {
	if pub == "" {
		return nil
	}
	var out []*codes.Error
	sp := r.Space.Space.Space
	if sameOrigin(sp.BaseURL, pub) && strings.TrimRight(sp.BaseURL, "/") != pub {
		out = append(out, &codes.Error{
			Code: codes.SpaceBaseURLMismatch, Path: "/space/base_url", Line: r.Space.Line("/space/base_url"),
			Detail: "space base_url " + sp.BaseURL + " is on this hub but the release is published under " + pub + "; set base_url to " + pub + " or every artefact link in space/prof.ttl resolves to another namespace",
		})
	}
	for _, b := range r.Bindings {
		if b.Profile == nil {
			continue
		}
		base, want := b.Profile.P.Profile.BaseURL, ProfileBase(pub, b.Profile.Token())
		if sameOrigin(base, pub) && strings.TrimRight(base, "/") != want {
			out = append(out, &codes.Error{
				Code: codes.ProfileBaseURLMismatch, Path: "/profile/base_url", Line: b.Profile.Doc.Line("/profile/base_url"),
				Detail: b.Profile.Doc.Label() + ": profile base_url " + base + " is on this hub but the hub serves the profile at " + want + "; the context URL and the schema $id would not resolve",
			})
		}
	}
	return out
}

// ProfileBase is the hub URL under which the artefacts of an ODRL profile token of a namespace are served.
func ProfileBase(pub, token string) string { return pub + "/profiles/odrl/" + token }

// sameOrigin reports whether two absolute URLs share scheme, host and port.
func sameOrigin(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	return err1 == nil && err2 == nil && ua.Host != "" && strings.EqualFold(ua.Scheme, ub.Scheme) && strings.EqualFold(ua.Host, ub.Host)
}

// nonEmpty returns nil for an empty gate list so applies_to is omitted.
func nonEmpty(gs []string) []string {
	if len(gs) == 0 {
		return nil
	}
	return append([]string{}, gs...)
}

// dedupe removes adjacent duplicates of a sorted list.
func dedupe(s []string) []string {
	out := []string{}
	for i, x := range s {
		if i == 0 || x != s[i-1] {
			out = append(out, x)
		}
	}
	return out
}
