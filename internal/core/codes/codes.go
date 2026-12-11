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

// Package codes holds the two closed code catalogs of specification 0.4: the Hub catalog and the Profile Language catalog.
// Both are embedded copies of spec/catalogs; a code outside them does not exist, except the laboratory POC_ codes (REQ-HUB-001, REQ-CLI-021).
package codes

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

// Code is a catalog identifier in UPPER_SNAKE_CASE.
type Code string

// Severity is error, warning or info.
type Severity string

// Severities of a code.
const (
	SevError   Severity = "error"
	SevWarning Severity = "warning"
	SevInfo    Severity = "info"
)

// Catalog names: the document that owns a code.
const (
	CatalogHub      = "hub"
	CatalogLanguage = "language"
)

// Entry is one catalog row; Emitter, Channel and Requirement belong to the Hub catalog, Phase to the language catalog.
type Entry struct {
	Code        Code
	Catalog     string
	Emitter     string
	Channel     string
	Phase       string
	Severity    string
	Requirement string
	Negative    string
}

// Hub catalog codes plus the LIFECYCLE_* codes of the language catalog that core/lifecycle emits.
const (
	APIUnauthenticated              Code = "API_UNAUTHENTICATED"
	APIForbiddenRole                Code = "API_FORBIDDEN_ROLE"
	APIPreconditionRequired         Code = "API_PRECONDITION_REQUIRED"
	APIPreconditionFailed           Code = "API_PRECONDITION_FAILED"
	APINotFound                     Code = "API_NOT_FOUND"
	APIInvalidState                 Code = "API_INVALID_STATE"
	NSSlugInvalid                   Code = "NS_SLUG_INVALID"
	NSExists                        Code = "NS_EXISTS"
	StewardExists                   Code = "STEWARD_EXISTS"
	VocabNameInvalid                Code = "VOCAB_NAME_INVALID"
	VocabExists                     Code = "VOCAB_EXISTS"
	VocabKindMismatch               Code = "VOCAB_KIND_MISMATCH"
	VocabMediaTypeMismatch          Code = "VOCAB_MEDIA_TYPE_MISMATCH"
	VocabUnparseable                Code = "VOCAB_UNPARSEABLE"
	VocabTooLarge                   Code = "VOCAB_TOO_LARGE"
	VocabUpstreamFailed             Code = "VOCAB_UPSTREAM_FAILED"
	ReleaseAborted                  Code = "RELEASE_ABORTED"
	SignerKeyNotPublished           Code = "SIGNER_KEY_NOT_PUBLISHED"
	DatesGraceOnCompatible          Code = "DATES_GRACE_ON_COMPATIBLE"
	DatesGraceTooShort              Code = "DATES_GRACE_TOO_SHORT"
	DatesJustificationRequired      Code = "DATES_JUSTIFICATION_REQUIRED"
	DatesNonMonotonic               Code = "DATES_NON_MONOTONIC"
	DatesTooManyVersions            Code = "DATES_TOO_MANY_VERSIONS"
	DatesRevocationTooEarly         Code = "DATES_REVOCATION_TOO_EARLY"
	DatesRevokeLeavesNoHead         Code = "DATES_REVOKE_LEAVES_NO_HEAD"
	DatesAlreadyRevoked             Code = "DATES_ALREADY_REVOKED"
	LifecycleStalenessLtTTL         Code = "LIFECYCLE_STALENESS_LT_TTL"
	LifecycleMinGrace               Code = "LIFECYCLE_MIN_GRACE"
	LifecycleGraceTooShort          Code = "LIFECYCLE_GRACE_TOO_SHORT"
	LifecycleSyncInterval           Code = "LIFECYCLE_SYNC_INTERVAL"
	LifecycleClockSkew              Code = "LIFECYCLE_CLOCK_SKEW"
	LifecycleLease                  Code = "LIFECYCLE_LEASE"
	LifecyclePropagation            Code = "LIFECYCLE_PROPAGATION"
	LifecycleMaxVersions            Code = "LIFECYCLE_MAX_VERSIONS"
	ConfigSchema                    Code = "CONFIG_SCHEMA"
	ConfigRulesSeedUnreadable       Code = "CONFIG_RULES_SEED_UNREADABLE"
	RulesSchema                     Code = "RULES_SCHEMA"
	RulesDuplicateID                Code = "RULES_DUPLICATE_ID"
	RulesDuplicatePriority          Code = "RULES_DUPLICATE_PRIORITY"
	RulesGateMessageMismatch        Code = "RULES_GATE_MESSAGE_MISMATCH"
	RulesUpstreamMissing            Code = "RULES_UPSTREAM_MISSING"
	SyncUnreachable                 Code = "SYNC_UNREACHABLE"
	SyncNamespaceNotFound           Code = "SYNC_NAMESPACE_NOT_FOUND"
	SyncMalformed                   Code = "SYNC_MALFORMED"
	SyncSignatureInvalid            Code = "SYNC_SIGNATURE_INVALID"
	SyncDidUnresolvable             Code = "SYNC_DID_UNRESOLVABLE"
	DidKeyRotated                   Code = "DID_KEY_ROTATED"
	DidRefreshFailed                Code = "DID_REFRESH_FAILED"
	SyncExpired                     Code = "SYNC_EXPIRED"
	SyncRollback                    Code = "SYNC_ROLLBACK"
	SyncSequenceConflict            Code = "SYNC_SEQUENCE_CONFLICT"
	SyncRevocationDropped           Code = "SYNC_REVOCATION_DROPPED"
	SyncDatesChanged                Code = "SYNC_DATES_CHANGED"
	SyncDatesInvalid                Code = "SYNC_DATES_INVALID"
	SyncManifestDigestMismatch      Code = "SYNC_MANIFEST_DIGEST_MISMATCH"
	SyncManifestSignatureInvalid    Code = "SYNC_MANIFEST_SIGNATURE_INVALID"
	SyncFileHashMismatch            Code = "SYNC_FILE_HASH_MISMATCH"
	SyncFileSetMismatch             Code = "SYNC_FILE_SET_MISMATCH"
	SyncIncoherent                  Code = "SYNC_INCOHERENT"
	ClientNotReady                  Code = "CLIENT_NOT_READY"
	ClientDegradedReject            Code = "CLIENT_DEGRADED_REJECT"
	ClientFailClosed                Code = "CLIENT_FAIL_CLOSED"
	NoVersionInForce                Code = "NO_VERSION_IN_FORCE"
	MessageUnparseable              Code = "MESSAGE_UNPARSEABLE"
	ContextNotInPackage             Code = "CONTEXT_NOT_IN_PACKAGE"
	VerdictViolation                Code = "VERDICT_VIOLATION"
	VerdictNotInHead                Code = "VERDICT_NOT_IN_HEAD"
	VerdictRecommendedNonconformant Code = "VERDICT_RECOMMENDED_NONCONFORMANT"
	VerdictShaclWarning             Code = "VERDICT_SHACL_WARNING"
	RuleDefaultReject               Code = "RULE_DEFAULT_REJECT"
	AgreementVersionRevoked         Code = "AGREEMENT_VERSION_REVOKED"
	AgreementUnknown                Code = "AGREEMENT_UNKNOWN"
	AgreementProfileMismatch        Code = "AGREEMENT_PROFILE_MISMATCH"
	AgreementRevocationScheduled    Code = "AGREEMENT_REVOCATION_SCHEDULED"
	AuditWillWarn                   Code = "AUDIT_WILL_WARN"
	AuditWillReject                 Code = "AUDIT_WILL_REJECT"
	ClockSkewExceeded               Code = "CLOCK_SKEW_EXCEEDED"
	BundleWithoutSpace              Code = "BUNDLE_WITHOUT_SPACE"
	SpaceBaseURLMismatch            Code = "SPACE_BASE_URL_MISMATCH"
	ProfileBaseURLMismatch          Code = "PROFILE_BASE_URL_MISMATCH"
)

//go:embed hub-codes.tsv
var hubTSV string

//go:embed language-codes.tsv
var languageTSV string

var catalog = merge(parse(hubTSV, CatalogHub), parse(languageTSV, CatalogLanguage))

// parse loads one embedded catalog table.
func parse(tsv, owner string) map[Code]Entry {
	out := map[Code]Entry{}
	for _, line := range strings.Split(tsv, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		switch {
		case owner == CatalogHub && len(f) == 6:
			out[Code(f[0])] = Entry{Code: Code(f[0]), Catalog: owner, Emitter: f[1], Channel: f[2], Severity: f[3], Requirement: f[4], Negative: f[5]}
		case owner == CatalogLanguage && len(f) == 5:
			out[Code(f[0])] = Entry{Code: Code(f[0]), Catalog: owner, Phase: f[1], Severity: f[2], Negative: f[4]}
		default:
			panic(fmt.Sprintf("codes: malformed %s catalog row %q", owner, line))
		}
	}
	return out
}

// merge joins the catalogs; a code owned by both is a programming error.
func merge(a, b map[Code]Entry) map[Code]Entry {
	for k, v := range b {
		if _, dup := a[k]; dup {
			panic("codes: " + string(k) + " is owned by both catalogs")
		}
		a[k] = v
	}
	return a
}

// All returns the entries of both catalogs.
func All() map[Code]Entry { return catalog }

// Of returns the entries of one catalog.
func Of(owner string) map[Code]Entry {
	out := map[Code]Entry{}
	for k, v := range catalog {
		if v.Catalog == owner {
			out[k] = v
		}
	}
	return out
}

// Lookup returns the catalog entry of c.
func Lookup(c Code) (Entry, bool) { e, ok := catalog[c]; return e, ok }

// SeverityOf returns the base severity of c; codes outside the catalogs are errors.
func SeverityOf(c Code) Severity {
	e, ok := catalog[c]
	if !ok {
		return SevError
	}
	s, _, _ := strings.Cut(e.Severity, "|")
	return Severity(s)
}

// Error is a coded failure with optional location.
type Error struct {
	Code   Code
	Detail string
	Path   string
	Line   int
}

// Error implements error.
func (e *Error) Error() string {
	if e.Detail == "" {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Detail
}

// New builds a coded error with a formatted detail.
func New(c Code, format string, args ...any) *Error {
	return &Error{Code: c, Detail: fmt.Sprintf(format, args...)}
}

// As extracts a coded error from err, if any.
func As(err error) (*Error, bool) {
	var ce *Error
	ok := errors.As(err, &ce)
	return ce, ok
}
