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

// Package dsl implements the structure and resolution phases for OdrlProfile documents, including the §9.4 operator–type table.
// Adopted ODRL terms are checked against the local vocabulary copy; other adoptions against profiles in the bundle (§12).
package dsl

import (
	"strings"
)

// orderedTypes are the datatypes that admit lt, lteq, gt and gteq (§9.4).
var orderedTypes = map[string]bool{
	"xsd:integer": true, "xsd:decimal": true, "xsd:double": true, "xsd:float": true,
	"xsd:date": true, "xsd:dateTime": true, "xsd:time": true,
}

// Operator families of §9.4.
var (
	orderedOps = map[string]bool{"lt": true, "lteq": true, "gt": true, "gteq": true}
	iriOps     = map[string]bool{"isA": true, "hasPart": true, "isPartOf": true}
	setOps     = map[string]bool{"isAnyOf": true, "isNoneOf": true, "isAllOf": true}
	stdOps     = map[string]bool{}
)

func init() {
	for _, o := range odrlOperators {
		stdOps[o] = true
	}
}

// Kind returns the effective value kind of a signature: explicit, implied by datatype, or by CURIE values.
func (s *Signature) Kind() string {
	switch {
	case s.ValueKind != "":
		return s.ValueKind
	case s.Datatype != "":
		return "literal"
	case len(s.Values) > 0 && allCURIE(s.Values):
		return "iri"
	case s.Scheme != "":
		return "iri"
	}
	return "literal"
}

// HasSetOperator reports whether the signature admits a multivalued right operand.
func (s *Signature) HasSetOperator() bool {
	for _, o := range s.Operators {
		if setOps[o] {
			return true
		}
	}
	return false
}

// SchemeMembers returns the non-retired right operands created by the profile that declare in_scheme scheme, ordered by IRI.
func (ix *Index) SchemeMembers(scheme string) []*Entry {
	want, ok := ix.Expand(scheme)
	if !ok {
		return nil
	}
	var out []*Entry
	for _, e := range ix.OfKind("right_operand", true) {
		if e.Created == nil {
			continue
		}
		for _, sc := range e.Created.InScheme {
			if iri, ok := ix.Expand(sc); ok && iri == want {
				out = append(out, e)
				break
			}
		}
	}
	return out
}

// Values returns the enumeration of a signature: its values, or the CURIEs of its scheme members.
func (ix *Index) Values(s *Signature) []string {
	if s == nil || s.Scheme == "" {
		if s == nil {
			return nil
		}
		return s.Values
	}
	var out []string
	for _, e := range ix.SchemeMembers(s.Scheme) {
		out = append(out, e.CURIE)
	}
	return out
}

// allCURIE reports whether every value looks like a CURIE.
func allCURIE(vs []string) bool {
	for _, v := range vs {
		if !strings.Contains(v, ":") || strings.Contains(v, " ") {
			return false
		}
	}
	return true
}

// validateProfile runs structure and resolution on one indexed profile; others resolves adoptions from sibling profiles.
func validateProfile(ix *Index, others []*Index, fs *Findings) {
	d := ix.Doc
	ref := func(ptr, curie string) {
		if curie == "" {
			return
		}
		if _, ok := ix.Expand(curie); !ok {
			fs.add(d, PhaseStructure, Error, CodePrefixUndeclared, ptr, "prefix of %s is not declared", curie)
		}
	}
	for _, e := range ix.Entries {
		if t := e.Created; t != nil {
			ref(e.Ptr+"/included_in", t.IncludedIn)
			ref(e.Ptr+"/subclass_of", t.SubclassOf)
			ref(e.Ptr+"/replaced_by", t.ReplacedBy)
			if t.Kind == "action" && t.IncludedIn == "" {
				fs.add(d, PhaseStructure, Warning, CodeIncludedInMissing, e.Ptr, "action %s has no included_in", t.ID)
			}
			if t.State() != "active" && t.ReplacedBy == "" {
				fs.add(d, PhaseStructure, Warning, CodeNoReplacement, e.Ptr, "%s term %s has no replaced_by", t.State(), t.ID)
			}
			for j, sc := range t.InScheme {
				ref(e.Ptr+"/in_scheme/"+itoa(j), sc)
			}
		}
		if e.Signature != nil {
			validateSignature(ix, e, fs)
		}
		if e.Created == nil {
			checkAdopted(ix, e, others, fs)
		}
	}
}

// validateSignature applies §9.4 and the value-kind rules of §9.2.
func validateSignature(ix *Index, e *Entry, fs *Findings) {
	d, s, ptr := ix.Doc, e.Signature, e.Ptr+"/signature"
	if s.Datatype != "" && !strings.HasPrefix(s.Datatype, "xsd:") {
		fs.add(d, PhaseStructure, Error, CodeSigValueKind, ptr+"/datatype", "datatype %s must be an xsd: type", s.Datatype)
	}
	if s.Datatype != "" && s.ValueKind == "iri" {
		fs.add(d, PhaseStructure, Error, CodeSigValueKind, ptr, "a datatype implies value_kind literal")
	}
	if s.Scheme != "" {
		if _, ok := ix.Expand(s.Scheme); !ok {
			fs.add(d, PhaseStructure, Error, CodePrefixUndeclared, ptr+"/scheme", "prefix of %s is not declared", s.Scheme)
		} else if len(ix.SchemeMembers(s.Scheme)) == 0 {
			fs.add(d, PhaseResolution, Error, CodeSchemeEmpty, ptr+"/scheme", "no active right_operand of the profile declares in_scheme %s", s.Scheme)
		}
	}
	for i, o := range s.Operators {
		optr := ptr + "/operators/" + itoa(i)
		switch {
		case orderedOps[o] && s.Datatype == "xsd:duration":
			fs.add(d, PhaseStructure, Warning, CodeSigOperatorType, optr, "%s on xsd:duration is only partially ordered", o)
		case orderedOps[o] && !orderedTypes[s.Datatype]:
			fs.add(d, PhaseStructure, Error, CodeSigOperatorType, optr, "%s requires an ordered datatype, not %q", o, s.Datatype)
		case iriOps[o] && s.Kind() != "iri":
			fs.add(d, PhaseStructure, Error, CodeSigOperatorType, optr, "%s requires value_kind iri", o)
		case !stdOps[o]:
			if oe, ok := ix.Lookup(o); !ok || oe.Kind != "operator" {
				fs.add(d, PhaseStructure, Error, CodeSigOperatorUnknown, optr, "operator %s is not an ODRL operator nor an operator of the profile", o)
			}
		}
	}
	if s.Kind() != "iri" {
		return
	}
	for i, v := range s.Values {
		vptr := ptr + "/values/" + itoa(i)
		if _, ok := ix.Expand(v); !ok {
			fs.add(d, PhaseStructure, Error, CodePrefixUndeclared, vptr, "prefix of %s is not declared", v)
			continue
		}
		if ve, ok := ix.Lookup(v); !ok || ve.Kind != "right_operand" {
			fs.add(d, PhaseStructure, Warning, CodeSigValueKind, vptr, "%s is not a right_operand of the profile", v)
		}
	}
}

// checkAdopted is resolution for one adopted term.
func checkAdopted(ix *Index, e *Entry, others []*Index, fs *Findings) {
	d := ix.Doc
	if strings.HasPrefix(e.CURIE, "odrl:") {
		kind, ok := odrlVocab[localName(e.CURIE)]
		switch {
		case !ok:
			fs.add(d, PhaseResolution, Error, CodeAdoptedUnknown, e.Ptr, "%s is not in the ODRL 2.2 vocabulary", e.CURIE)
		case kind != e.Kind:
			fs.add(d, PhaseResolution, Error, CodeAdoptedKindMismatch, e.Ptr, "%s is a %s in ODRL, not a %s", e.CURIE, kind, e.Kind)
		}
		return
	}
	for _, o := range others {
		if o == ix {
			continue
		}
		if src, ok := o.byIRI[e.IRI]; ok && src.Created != nil {
			if src.Kind != e.Kind {
				fs.add(d, PhaseResolution, Error, CodeAdoptedKindMismatch, e.Ptr, "%s is a %s in %s, not a %s", e.CURIE, src.Kind, o.P.Profile.ID, e.Kind)
			}
			return
		}
	}
	fs.add(d, PhaseResolution, Error, CodeAdoptedUnknown, e.Ptr, "%s is not defined by ODRL nor by any profile in the bundle", e.CURIE)
}
