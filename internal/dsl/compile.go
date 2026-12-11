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

// Package dsl implements the compilation pipeline: load (syntax), index and validate (structure, resolution), diff against the previous release (evolution), emit, check outputs (artifacts).
// A bundle is one SpaceProfile plus the OdrlProfiles it binds; each slot's artefacts carry the gates of its binding (§5, §13).
package dsl

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"path"
	"sort"
	"strings"

	"github.com/ging/alexandria/internal/core/canon"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/schemas"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/core/shacl"
)

// Options configure a compilation; PreviousDigests maps package paths of the previous release to their hex SHA-256.
type Options struct {
	Previous        []Source
	PreviousDigests map[string]string
	Vendor          Vendor
	Defaults        lifecycle.Params
}

// Artifact is one generated or vendored file of the output.
type Artifact struct {
	Path      string
	MediaType string
	Role      string
	Slot      string
	AppliesTo []string
	URL       string
	Bytes     []byte
}

// LockArtifact is one artefact of a binding in space-lock.json.
type LockArtifact struct {
	Path      string   `json:"path"`
	Role      string   `json:"role"`
	MediaType string   `json:"media_type"`
	SHA256    string   `json:"sha256"`
	AppliesTo []string `json:"applies_to"`
}

// LockBinding is the resolved form of a binding in space-lock.json (§13.2).
type LockBinding struct {
	Slot       string         `json:"slot"`
	Profile    string         `json:"profile"`
	Source     string         `json:"source"`
	Version    string         `json:"version"`
	Obligation string         `json:"obligation"`
	Artifacts  []LockArtifact `json:"artifacts"`
}

// Lock is space-lock.json, an informative output of the command-line compiler; the hub package does not carry it.
type Lock struct {
	Space     string              `json:"space"`
	Version   string              `json:"version"`
	Manifest  string              `json:"manifest,omitempty"`
	Lifecycle lifecycle.Params    `json:"lifecycle"`
	Profiles  map[string][]string `json:"profiles,omitempty"`
	Bindings  []LockBinding       `json:"bindings"`
}

// Result is the outcome of a compilation; Artifacts is empty when there are errors.
type Result struct {
	Space     *Document
	Profiles  []*Index
	Bindings  []*Resolved
	Artifacts []Artifact
	Lock      *Lock
	Bump      *BumpInfo
	Findings  Findings
}

// OK reports whether the compilation has no errors.
func (r *Result) OK() bool { return len(r.Findings.Errors()) == 0 }

// Compile runs the whole pipeline on a bundle.
func Compile(opt Options, srcs ...Source) *Result {
	r := &Result{}
	docs, fs := Load(srcs...)
	r.Findings = fs
	normalizeBundleVersions(docs, &r.Findings)
	for _, d := range docs {
		switch {
		case d.Odrl != nil:
			r.Profiles = append(r.Profiles, NewIndex(d, &r.Findings))
		case r.Space != nil:
			r.Findings.add(d, PhaseStructure, Error, CodeSchema, "", "a bundle has at most one SpaceProfile; %s already defines one", r.Space.Label())
		default:
			r.Space = d
		}
	}
	prevProfiles, prevSpace := loadPrevious(opt)
	all := append(append([]*Index{}, r.Profiles...), prevProfiles...)
	for _, ix := range r.Profiles {
		validateProfile(ix, all, &r.Findings)
	}
	if r.Space != nil {
		// Internal bindings must resolve against the current bundle so every package stays self-contained.
		r.Bindings = validateSpace(r.Space, r.Profiles, opt, &r.Findings)
		checkUnboundProfiles(r)
	}
	if r.OK() {
		versioning(r, prevProfiles, prevSpace, opt)
		checkVendoredContent(r, opt.PreviousDigests)
	}
	if r.Findings = gatePhases(r.Findings); !r.OK() {
		return r
	}
	r.emit(opt.Defaults)
	r.checkOutputs()
	if !r.OK() {
		r.Artifacts, r.Lock = nil, nil
	}
	return r
}

// phaseOrder ranks the phases in pipeline order.
var phaseOrder = map[string]int{PhaseSyntax: 0, PhaseStructure: 1, PhaseResolution: 2, PhaseEvolution: 3, PhaseArtifacts: 4}

// gatePhases keeps only the findings up to the first phase with an error, since a phase runs only when the earlier ones passed.
func gatePhases(fs Findings) Findings {
	first := len(phaseOrder)
	for _, f := range fs {
		if f.Severity == Error && phaseOrder[f.Phase] < first {
			first = phaseOrder[f.Phase]
		}
	}
	out := Findings{}
	for _, f := range fs {
		if phaseOrder[f.Phase] <= first {
			out = append(out, f)
		}
	}
	return out
}

// VendoredPath is the package path of a vendored file.
func VendoredPath(slot, version, file string) string {
	return path.Join("profiles", slot, "vendored", version, file)
}

// checkVendoredContent rejects a vendored binding whose version is already released with other bytes.
func checkVendoredContent(r *Result, prev map[string]string) {
	if len(prev) == 0 || r.Space == nil {
		return
	}
	for _, b := range r.Bindings {
		if b.Vendored == nil {
			continue
		}
		dir := VendoredPath(b.Binding.Slot, b.Version, "") + "/"
		now := map[string]string{}
		for _, va := range b.Vendored.Artifacts {
			sum := sha256.Sum256(va.Bytes)
			now[VendoredPath(b.Binding.Slot, b.Version, va.Path)] = hex.EncodeToString(sum[:])
		}
		var changed []string
		for p, d := range prev {
			if strings.HasPrefix(p, dir) && now[p] != d {
				changed = append(changed, p)
			}
		}
		for p := range now {
			if _, ok := prev[p]; !ok && hasPrefixIn(prev, dir) {
				changed = append(changed, p)
			}
		}
		if len(changed) > 0 {
			sort.Strings(changed)
			r.Findings.add(r.Space, PhaseEvolution, Error, CodeVendoredChanged, b.Ptr+"/version", "vendored %s %s differs from the copy in the previous release (%s); a different content needs a different version", b.Binding.Profile, b.Version, strings.Join(changed, ", "))
		}
	}
}

// hasPrefixIn reports whether some key of m starts with prefix.
func hasPrefixIn(m map[string]string, prefix string) bool {
	for k := range m {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

// LockDigests reads the artefact digests of a space-lock.json, keyed by package path.
func LockDigests(raw []byte) (map[string]string, error) {
	var l Lock
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, b := range l.Bindings {
		for _, a := range b.Artifacts {
			out[a.Path] = a.SHA256
		}
	}
	return out, nil
}

// normalizeBundleVersions inherits space.version for OdrlProfiles that omit profile.version.
func normalizeBundleVersions(docs []*Document, fs *Findings) {
	var spaceVer string
	for _, d := range docs {
		if d.Space != nil && d.Space.Space.Version != "" {
			spaceVer = d.Space.Space.Version
			break
		}
	}
	for _, d := range docs {
		if d.Odrl == nil || d.Odrl.Profile.Version != "" {
			continue
		}
		if spaceVer == "" {
			if fs != nil {
				fs.add(d, PhaseStructure, Error, CodeSchema, "/profile/version", "profile.version is required when compiling an OdrlProfile without a SpaceProfile")
			}
			continue
		}
		d.Odrl.Profile.Version = spaceVer
		d.JSON = withProfileVersionJSON(d.JSON, spaceVer)
	}
}

// withProfileVersionJSON injects profile.version into a document's JSON representation for evolution equality checks.
func withProfileVersionJSON(raw []byte, version string) []byte {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw
	}
	if p, ok := m["profile"].(map[string]any); ok {
		p["version"] = version
		if b, err := json.Marshal(m); err == nil {
			return b
		}
	}
	return raw
}

// checkUnboundProfiles flags every OdrlProfile release of the bundle that is neither bound nor adopted from by a bound profile, unless its binding failed.
func checkUnboundProfiles(r *Result) {
	bound := map[*Index]bool{}
	resolvedSlots := map[string]bool{}
	for _, b := range r.Bindings {
		resolvedSlots[b.Binding.Slot] = true
		if b.Profile != nil {
			bound[b.Profile] = true
		}
	}
	for ix := range bound {
		for _, src := range adoptedSources(ix, r.Profiles) {
			bound[src] = true
		}
	}
	unresolvedIDs := map[string]bool{}
	for _, b := range r.Space.Space.Bindings {
		if b.Source == "internal" && !resolvedSlots[b.Slot] {
			unresolvedIDs[b.Profile] = true
		}
	}
	for _, ix := range r.Profiles {
		id := ix.P.Profile.ID
		if !bound[ix] && !unresolvedIDs[id] {
			r.Findings.add(ix.Doc, PhaseResolution, Error, CodeProfileUnbound, "/profile/id", "profile %s %s is not bound by SpaceProfile; a deprecation travels in an earlier release of the space, not as an extra document", id, ix.P.Profile.Version)
		}
	}
}

// adoptedSources returns the bundle profiles that create a term ix adopts.
func adoptedSources(ix *Index, profiles []*Index) []*Index {
	var out []*Index
	for _, o := range profiles {
		if o == ix {
			continue
		}
		for _, e := range ix.Entries {
			if src, ok := o.byIRI[e.IRI]; e.Created == nil && ok && src.Created != nil {
				out = append(out, o)
				break
			}
		}
	}
	return out
}

// loadPrevious loads the previous release's sources, ignoring their findings.
func loadPrevious(opt Options) ([]*Index, *Document) {
	if len(opt.Previous) == 0 {
		return nil, nil
	}
	docs, _ := Load(opt.Previous...)
	normalizeBundleVersions(docs, nil)
	var ixs []*Index
	var space *Document
	var discard Findings
	for _, d := range docs {
		if d.Odrl != nil {
			ixs = append(ixs, NewIndex(d, &discard))
		} else if space == nil {
			space = d
		}
	}
	return ixs, space
}

// versioning is evolution for every profile of the bundle and for the space.
func versioning(r *Result, prevProfiles []*Index, prevSpace *Document, opt Options) {
	r.Bump = computeBump(r, prevProfiles, prevSpace, opt)
	known := append(append([]*Index{}, prevProfiles...), r.Profiles...)
	for _, ix := range r.Profiles {
		if same := sameRelease(ix, prevProfiles); same != nil {
			if !jsonEqual(same.Doc.JSON, ix.Doc.JSON) {
				r.Findings.add(ix.Doc, PhaseEvolution, Error, CodeProfileVersionChanged, "/profile/version", "%s %s is already released with other content", ix.P.Profile.ID, ix.P.Profile.Version)
			}
			continue
		}
		if prev := predecessor(ix, known); prev != nil {
			diffProfiles(prev, ix, &r.Findings)
		}
	}
	if r.Space == nil || prevSpace == nil || prevSpace.Space == nil {
		return
	}
	if prevSpace.Space.Space.Version == r.Space.Space.Space.Version {
		if !jsonEqual(prevSpace.JSON, r.Space.JSON) {
			r.Findings.add(r.Space, PhaseEvolution, Error, CodeProfileVersionChanged, "/space/version", "space %s is already released with other content", r.Space.Space.Space.Version)
		}
		return
	}
	var discard Findings
	prevRes := validateSpace(prevSpace, prevProfiles, opt, &discard)
	diffSpaces(prevSpace, r.Space, prevRes, r.Bindings, &r.Findings)
}

// sameRelease returns a previous release with the same id and version.
func sameRelease(ix *Index, prev []*Index) *Index {
	for _, p := range prev {
		if p.P.Profile.ID == ix.P.Profile.ID && p.P.Profile.Version == ix.P.Profile.Version {
			return p
		}
	}
	return nil
}

// predecessor returns the greatest known release of the same profile below ix.
func predecessor(ix *Index, known []*Index) *Index {
	v, err := semver.Parse(ix.P.Profile.Version)
	if err != nil {
		return nil
	}
	var best *Index
	var bestV semver.Version
	for _, k := range known {
		kv, err := semver.Parse(k.P.Profile.Version)
		if err != nil || k == ix || k.P.Profile.ID != ix.P.Profile.ID || !semver.Less(kv, v) {
			continue
		}
		if best == nil || semver.Less(bestV, kv) {
			best, bestV = k, kv
		}
	}
	return best
}

// ProfileDir is the directory of a profile's artefacts inside a package.
func ProfileDir(ix *Index) string {
	return path.Join("profiles", "odrl", ix.Token(), ix.P.Profile.Version)
}

// profileFiles renders all artefacts of a profile, keyed by file name.
func profileFiles(ix *Index) map[string][]byte {
	out := map[string][]byte{
		"vocab.ttl": emitVocab(ix), "context.jsonld": emitContext(ix), "shapes.ttl": emitShapes(ix),
		"schema.json": emitSchema(ix), "prof.ttl": emitProf(ix), "spec.html": emitSpec(ix),
	}
	return out
}

// fileRoles maps a generated file to its package role and media type.
var fileRoles = map[string][2]string{
	"vocab.ttl": {"vocabulary", "text/turtle"}, "context.jsonld": {"context", "application/ld+json"},
	"shapes.ttl": {"shacl", "text/turtle"}, "schema.json": {"json-schema", "application/schema+json"},
	"prof.ttl": {"prof", "text/turtle"}, "spec.html": {"specification", "text/html"},
}

// gatesFor returns the gates of a binding that use a role.
func gatesFor(b *Resolved, role string) []string {
	out := []string{}
	if b == nil {
		return out
	}
	for _, c := range b.Binding.Conformance {
		if c.Role == role {
			out = append(out, c.AppliesTo)
		}
	}
	sort.Strings(out)
	return dedupe(out)
}

// emitProfile renders and appends every artefact of an OdrlProfile with optional binding gates.
func (r *Result) emitProfile(ix *Index, b *Resolved) {
	files := profileFiles(ix)
	for _, name := range sortedKeysOf(files) {
		role := fileRoles[name]
		a := Artifact{Path: path.Join(ProfileDir(ix), name), MediaType: role[1], Role: role[0], Slot: "odrl", AppliesTo: gatesFor(b, role[0]), Bytes: files[name]}
		if name == "context.jsonld" {
			a.URL = ContextURL(ix)
		}
		r.Artifacts = append(r.Artifacts, a)
	}
}

// emit renders the profile artefacts, the vendored copies and, for a bundle with a space, the space artefacts.
func (r *Result) emit(defaults lifecycle.Params) {
	if r.Space == nil {
		for _, ix := range r.Profiles {
			r.emitProfile(ix, nil)
		}
		return
	}
	emitted := map[*Index]bool{}
	for _, b := range r.Bindings {
		if b.Profile != nil && !emitted[b.Profile] {
			emitted[b.Profile] = true
			r.emitProfile(b.Profile, b)
		}
	}
	for _, b := range r.Bindings {
		if v := b.Vendored; v != nil {
			for _, va := range v.Artifacts {
				r.Artifacts = append(r.Artifacts, Artifact{
					Path: VendoredPath(b.Binding.Slot, b.Version, va.Path), MediaType: va.MediaType,
					Role: va.Role, Slot: b.Binding.Slot, AppliesTo: gatesFor(b, va.Role), URL: va.URL, Bytes: va.Bytes,
				})
			}
		}
	}
	r.Artifacts = append(r.Artifacts,
		Artifact{Path: "space/prof.ttl", MediaType: "text/turtle", Role: "prof", AppliesTo: []string{}, Bytes: r.spaceProf()},
		Artifact{Path: "space/shacl-union.ttl", MediaType: "text/turtle", Role: "shacl-union", AppliesTo: []string{}, Bytes: r.shaclUnion()},
		Artifact{Path: "space/spec.html", MediaType: "text/html", Role: "specification", AppliesTo: []string{}, Bytes: r.spaceSpec()})
	r.Lock = r.buildLock(defaults)
}

// buildLock assembles space-lock.json from the resolved bindings and their artefacts.
func (r *Result) buildLock(defaults lifecycle.Params) *Lock {
	params, _ := spaceLifecycleWith(defaults, r.Space.Space)
	l := &Lock{Space: r.Space.Space.Space.ID, Version: r.Space.Space.Space.Version, Lifecycle: params, Profiles: map[string][]string{}}
	for _, b := range r.Bindings {
		lb := LockBinding{Slot: b.Binding.Slot, Profile: b.Binding.Profile, Source: b.Binding.Source, Version: b.Version, Obligation: b.Binding.Obligation, Artifacts: []LockArtifact{}}
		for _, a := range r.Artifacts {
			if a.Slot == b.Binding.Slot {
				sum := sha256.Sum256(a.Bytes)
				lb.Artifacts = append(lb.Artifacts, LockArtifact{Path: a.Path, Role: a.Role, MediaType: a.MediaType, SHA256: hex.EncodeToString(sum[:]), AppliesTo: a.AppliesTo})
			}
		}
		l.Bindings = append(l.Bindings, lb)
		if b.Profile != nil {
			l.Profiles[b.Binding.Slot] = []string{b.Binding.Profile, b.Binding.Profile + "/" + b.Version}
		} else {
			l.Profiles[b.Binding.Slot] = []string{b.Binding.Profile}
		}
	}
	return l
}

// JSON renders a lock in canonical form.
func (l *Lock) JSON() []byte {
	b, _ := canon.Marshal(l)
	return b
}

// spaceProf renders the PROF manifest of the space: one isProfileOf per binding and one descriptor per artefact.
func (r *Result) spaceProf() []byte {
	s := r.Space.Space.Space
	base := strings.TrimRight(s.BaseURL, "/") + "/" + s.Version + "/"
	t := newTurtle(map[string]string{"prof": "http://www.w3.org/ns/dx/prof/", "dct": Reserved["dct"], "owl": Reserved["owl"], "alx": Reserved["alx"]})
	var of, res []string
	for _, b := range r.Bindings {
		of = append(of, "<"+b.Binding.Profile+">")
	}
	for i := range r.Artifacts {
		res = append(res, fmt.Sprintf("<%s#r%d>", s.ID, i))
	}
	t.subject("<"+s.ID+">", p("a", "prof:Profile"), p("dct:title", langLits(s.Title)...), p("owl:versionInfo", lit(s.Version)),
		p("dct:publisher", "<"+s.Operator+">"), p("prof:isProfileOf", sortedStrings(of)...), p("prof:hasResource", res...))
	for i, a := range r.Artifacts {
		t.subject(fmt.Sprintf("<%s#r%d>", s.ID, i), p("a", "prof:ResourceDescriptor"), p("alx:role", lit(a.Role)),
			p("alx:slot", optLit(a.Slot)), p("alx:appliesTo", litsOf(a.AppliesTo)...),
			p("prof:hasArtifact", "<"+base+a.Path+">"), p("dct:format", "<https://www.iana.org/assignments/media-types/"+a.MediaType+">"))
	}
	return t.bytes()
}

// litsOf renders strings as literals.
func litsOf(xs []string) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, lit(x))
	}
	return out
}

// shaclUnion concatenates the SHACL artefacts of mandatory bindings, indexed by gate.
func (r *Result) shaclUnion() []byte {
	var b bytes.Buffer
	b.WriteString("# SHACL union of the mandatory bindings, indexed by gate. Each section is a complete Turtle document.\n\n")
	byGate := map[string][]Artifact{}
	for _, a := range r.Artifacts {
		if a.Role != "shacl" {
			continue
		}
		for _, bnd := range r.Bindings {
			if bnd.Binding.Slot == a.Slot && bnd.Binding.Obligation == "mandatory" {
				for _, g := range a.AppliesTo {
					byGate[g] = append(byGate[g], a)
				}
			}
		}
	}
	for _, g := range sortedKeysOfArtifacts(byGate) {
		for _, a := range byGate[g] {
			fmt.Fprintf(&b, "# gate %s · slot %s · %s\n", g, a.Slot, a.Path)
			b.Write(a.Bytes)
			b.WriteString("\n")
		}
	}
	return b.Bytes()
}

// spaceSpec renders the table of bindings.
func (r *Result) spaceSpec() []byte {
	s := r.Space.Space.Space
	esc := html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><title>%s %s</title></head><body>\n<h1>%s</h1>\n", esc(s.Title["en"]), esc(s.Version), esc(s.Title["en"]))
	fmt.Fprintf(&b, "<p><code>%s</code> version %s, governed by <code>%s</code>.</p>\n", esc(s.ID), esc(s.Version), esc(s.Operator))
	b.WriteString("<table><tr><th>Slot</th><th>Profile</th><th>Source</th><th>Version</th><th>Obligation</th><th>Gates</th></tr>\n")
	for _, bd := range r.Bindings {
		var gates []string
		for _, c := range bd.Binding.Conformance {
			gates = append(gates, c.Role+" @ "+c.AppliesTo)
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			esc(bd.Binding.Slot), esc(bd.Binding.Profile), esc(bd.Binding.Source), esc(bd.Version), esc(bd.Binding.Obligation), esc(strings.Join(gates, ", ")))
	}
	b.WriteString("</table>\n</body></html>\n")
	return []byte(b.String())
}

// checkOutputs is the artifacts phase: JSON parses, schemas compile, contexts expand offline, Turtle parses, shapes are SHACL Core, parity holds and all expected artefacts exist.
func (r *Result) checkOutputs() {
	for _, a := range r.Artifacts {
		var err error
		switch {
		case a.Role == "json-schema":
			_, err = schemas.Compile(a.Bytes)
		case strings.HasSuffix(a.MediaType, "json"):
			if !json.Valid(a.Bytes) {
				err = fmt.Errorf("not valid JSON")
			}
		case a.MediaType == "text/turtle":
			err = shacl.ParseTurtle(a.Bytes)
		}
		if err == nil && a.Role == "context" && a.Slot == "odrl" {
			err = r.checkMapping(a)
		}
		if err == nil && a.Role == "shacl" {
			err = r.checkShapes(a)
		}
		if err != nil {
			r.Findings.add(r.Space, PhaseArtifacts, Error, CodeOutputInvalid, "", "%s: %v", a.Path, err)
		}
	}
	r.checkParity()
	r.checkCompleteness()
}

// checkShapes rejects shapes outside SHACL Core and shapes the engine cannot compile.
func (r *Result) checkShapes(a Artifact) error {
	used, err := shacl.UnsupportedFeatures(a.Bytes)
	if err != nil {
		return err
	}
	if len(used) > 0 {
		r.Findings.add(r.Space, PhaseArtifacts, Error, CodeShaclUnsupported, "", "%s uses %s; shapes must be SHACL Core", a.Path, strings.Join(used, ", "))
		return nil
	}
	_, err = shacl.Compile(a.Bytes)
	return err
}

// checkParity runs the parity corpus of every emitted profile through its schema.json and shapes.ttl.
func (r *Result) checkParity() {
	byPath := map[string][]byte{}
	for _, a := range r.Artifacts {
		byPath[a.Path] = a.Bytes
	}
	for _, ix := range r.Profiles {
		schema, shapes := byPath[path.Join(ProfileDir(ix), "schema.json")], byPath[path.Join(ProfileDir(ix), "shapes.ttl")]
		if schema == nil || shapes == nil {
			continue
		}
		if err := checkParity(ix, schema, shapes); err != nil {
			r.Findings.add(ix.Doc, PhaseArtifacts, Error, CodeParityMismatch, "", "%s: %v", ix.P.Profile.ID, err)
		}
	}
}

// expectedProfileFileNames lists every artefact filename an OdrlProfile must produce.
func expectedProfileFileNames() []string {
	return []string{"context.jsonld", "prof.ttl", "schema.json", "shapes.ttl", "spec.html", "vocab.ttl"}
}

// checkCompleteness verifies that every bound profile, conformance gate and space file was emitted.
func (r *Result) checkCompleteness() {
	byPath := map[string]bool{}
	for _, a := range r.Artifacts {
		byPath[a.Path] = true
	}
	if r.Space == nil {
		for _, ix := range r.Profiles {
			for _, name := range expectedProfileFileNames() {
				p := path.Join(ProfileDir(ix), name)
				if !byPath[p] {
					r.Findings.add(ix.Doc, PhaseArtifacts, Error, CodeArtifactMissing, "", "expected artefact %s was not emitted", p)
				}
			}
		}
		return
	}
	for _, p := range []string{"space/prof.ttl", "space/shacl-union.ttl", "space/spec.html"} {
		if !byPath[p] {
			r.Findings.add(r.Space, PhaseArtifacts, Error, CodeArtifactMissing, "", "expected space artefact %s was not emitted", p)
		}
	}
	for _, b := range r.Bindings {
		if b.Profile != nil {
			for _, name := range expectedProfileFileNames() {
				p := path.Join(ProfileDir(b.Profile), name)
				if !byPath[p] {
					r.Findings.add(r.Space, PhaseArtifacts, Error, CodeArtifactMissing, b.Ptr, "expected profile artefact %s was not emitted", p)
				}
			}
		}
		for _, cf := range b.Binding.Conformance {
			if !r.hasGateArtifact(b.Binding.Slot, cf.Role, cf.AppliesTo) {
				r.Findings.add(r.Space, PhaseArtifacts, Error, CodeArtifactMissing, b.Ptr+"/conformance", "slot %s emitted no %s artefact for gate %s", b.Binding.Slot, cf.Role, cf.AppliesTo)
			}
		}
	}
}

// hasGateArtifact reports whether r.Artifacts contains an entry matching slot, role and gate.
func (r *Result) hasGateArtifact(slot, role, gate string) bool {
	for _, a := range r.Artifacts {
		if a.Slot != slot || a.Role != role {
			continue
		}
		for _, g := range a.AppliesTo {
			if g == gate {
				return true
			}
		}
	}
	return false
}

// checkMapping runs the JSON-LD check on the context of the profile that produced a mapping artefact.
func (r *Result) checkMapping(a Artifact) error {
	for _, ix := range r.Profiles {
		if a.Path == path.Join(ProfileDir(ix), "context.jsonld") {
			return checkContext(ix, a.Bytes)
		}
	}
	return nil
}

// sortedKeysOf returns the keys of a byte map in order.
func sortedKeysOf(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortedKeysOfArtifacts returns the keys of an artefact index in order.
func sortedKeysOfArtifacts(m map[string][]Artifact) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
