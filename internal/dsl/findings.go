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

// Package dsl defines the validation findings of the language with severity, code, phase, document, JSON pointer and source line.
// Codes form the closed catalog of the Profile Language document (internal/core/codes/language.tsv); the hub catalog is separate.
package dsl

import (
	"fmt"
	"sort"
)

// Severities of a finding; warnings never block a compilation.
const (
	Error   = "error"
	Warning = "warning"
)

// Validation phases, in pipeline order; a finding's Level is one of them.
const (
	PhaseSyntax     = "syntax"
	PhaseStructure  = "structure"
	PhaseResolution = "resolution"
	PhaseEvolution  = "evolution"
	PhaseArtifacts  = "artifacts"
)

// Codes of the Profile Language catalog, grouped by the phase that emits them.
const (
	CodeYAML                  = "YAML"
	CodeSchema                = "SCHEMA"
	CodeTermDupID             = "TERM_DUP_ID"
	CodeTermAdoptedCollision  = "TERM_ADOPTED_COLLISION"
	CodeAliasCollision        = "ALIAS_COLLISION"
	CodePrefixUndeclared      = "PREFIX_UNDECLARED"
	CodeProfileIDIsNamespace  = "PROFILE_ID_IS_NAMESPACE"
	CodeSigOperatorType       = "SIG_OPERATOR_TYPE"
	CodeSigOperatorUnknown    = "SIG_OPERATOR_UNKNOWN"
	CodeSigValueKind          = "SIG_VALUE_KIND"
	CodeIncludedInMissing     = "ACTION_INCLUDED_IN_MISSING"
	CodeNoReplacement         = "TERM_NO_REPLACEMENT"
	CodeSlotDup               = "SLOT_DUP"
	CodeMandatoryUnverifiable = "MANDATORY_UNVERIFIABLE"
	CodeViaCycle              = "VIA_CYCLE"
	CodeAdoptedKindMismatch   = "ADOPTED_KIND_MISMATCH"
	CodeAdoptedUnknown        = "ADOPTED_UNKNOWN"
	CodeBindingUnresolved     = "BINDING_UNRESOLVED"
	CodeBindingBaseMismatch   = "BINDING_BASE_MISMATCH"
	CodeProfileUnbound        = "PROFILE_UNBOUND"
	CodeArtifactMissing       = "ARTIFACT_MISSING"
	CodeProfileVersionChanged = "PROFILE_VERSION_CHANGED"
	CodeVersionBumpTooLow     = "VERSION_BUMP_TOO_LOW"
	CodeTermRemoved           = "TERM_REMOVED"
	CodeRetiredNoDeprecation  = "TERM_RETIRED_WITHOUT_DEPRECATION"
	CodeNamespaceChanged      = "NAMESPACE_CHANGED"
	CodeOutputInvalid         = "OUTPUT_INVALID"
	CodeTermPrefixRequired    = "TERM_PREFIX_REQUIRED"
	CodeSchemeEmpty           = "SCHEME_EMPTY"
	CodeBindingVersion        = "BINDING_VERSION_MISMATCH"
	CodeTermMeaningChanged    = "TERM_MEANING_CHANGED"
	CodeVendoredChanged       = "VENDORED_CONTENT_CHANGED"
	CodeSpaceIDChanged        = "SPACE_ID_CHANGED"
	CodeShaclUnsupported      = "SHACL_UNSUPPORTED_FEATURE"
	CodeParityMismatch        = "PARITY_MISMATCH"
)

// Finding is one validation result.
type Finding struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Phase    string `json:"phase"`
	Document string `json:"document,omitempty"`
	Path     string `json:"path,omitempty"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
}

// String renders a finding as "severity phase CODE doc:line path message".
func (f Finding) String() string {
	return fmt.Sprintf("%-7s %-10s %-34s %s:%d %s %s", f.Severity, f.Phase, f.Code, f.Document, f.Line, f.Path, f.Message)
}

// Findings is an ordered list of results.
type Findings []Finding

// add appends a finding located in document d at pointer ptr.
func (fs *Findings) add(d *Document, phase, sev, code, ptr, format string, args ...any) {
	f := Finding{Severity: sev, Code: code, Phase: phase, Path: ptr, Message: fmt.Sprintf(format, args...)}
	if d != nil {
		f.Document, f.Line = d.Label(), d.Line(ptr)
	}
	*fs = append(*fs, f)
}

// Errors returns the findings of severity error.
func (fs Findings) Errors() Findings {
	var out Findings
	for _, f := range fs {
		if f.Severity == Error {
			out = append(out, f)
		}
	}
	return out
}

// Sorted returns the findings ordered by document, line and code, for deterministic reports.
func (fs Findings) Sorted() Findings {
	out := append(Findings(nil), fs...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Document != out[j].Document {
			return out[i].Document < out[j].Document
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Code < out[j].Code
	})
	return out
}
