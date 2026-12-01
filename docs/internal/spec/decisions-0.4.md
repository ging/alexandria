# Specification 0.4 — Decision Record

Input for drafting the 0.4 documents and ADR 0011. Decided on 2026-12-01 in a question-by-question review against spec 0.2.1, the 0.3.0 implementation and the code at `e88235b`.
Baseline: the deliberate 0.3.0 changes are accepted (namespaces, admin/steward roles, VC 2.0 + `eddsa-jcs-2022`, public version listing, no transparency log, no emergency releases, rule sets, hub vocabularies). Where text and code disagree, the code wins unless stated otherwise below.

Legend: **[code]** = the code already does this · **[change]** = code must change · **[spec]** = text only.

## 1. Documents and naming

| Decision | Status |
| --- | --- |
| Normative text in English | [spec] |
| Two documents: *Profile Language* and *Vocabulary Hub* (hub + edge client). The language drops its distribution/lifecycle part and refers to the hub document | [spec] |
| Parts get semantic names only (Problem Statement, Design Principles, System, Hub, Edge Client, Codes, Worked Example, Open Questions); no F0–F7 | [spec] |
| Validation levels renamed in spec **and** code: N1 `syntax`, N2 `structure`, N3 `resolution`, N4 `evolution`, N5 `artifacts` (field `level` of compiler findings) | [change] |
| Opaque invariant IDs (S1–S13, V1–V4, A1–A5, DATE-n, REV-n, CFG/RULE-n, PRE-nn, DP-n, R-n, G-n, Q-n) become semantic slugs, e.g. `sync.listing-expired`, `date.monotonic` | [spec] |
| `REQ-XXX-NNN` stay stable: new ones take the next free number, removed ones are marked *withdrawn* and never reused | [spec] |
| Normative text uses role names (Hub, Edge Client, Profile Compiler); `alexandria-*` binaries only in informative notes | [spec] |
| Base IRIs stay `https://w3id.org/alexandria-vhub/…`; register the namespace on w3id.org (closes Q18); self-hosted remains the fallback | [spec] + action |
| Problem 3a is completed (semantic blindness of DSP JSON Schema = motivation for SHACL); duplicated Problem 1 block removed; F0 terminology aligned (`new_content_from`, `enforced_from`, `revoked_from`, no "calendar") | [spec] |
| Spec lives in `docs/internal/spec/` (versioned; `.gitignore` exception added). ADR 0011 summarises this revision; `DECISIONS.md`, `OPEN_QUESTIONS.md`, `PROFILES_DSL.md` are absorbed and deleted | [spec] |
| Informative annex *Laboratory mode*: `did:key`, PoC JSON compiler, fake IdP, file clock, self-signed TLS, insecure localhost | [spec] |
| `docs/internal/spec/future-work.md` collects non-blocking topics (see §10) | [spec] |

## 2. Scope

| Decision | Status |
| --- | --- |
| Only the DSL (`alexandria.profiles/v1`) is a normative draft format; `compiler: poc` stays as laboratory mode | [code] |
| Hub vocabularies (hosted / proxy, revisions, host allow-list) are normative | [code] |
| Edge Client has two normative modes with identical verdicts: `proxy` and `validator` (Envoy `ext_authz` contract) | [code] |
| Package format and verification are defined inside the Hub document; dependency on *Governance rev. 2 §16–§19* removed | [spec] |

## 3. Package

| Decision | Status |
| --- | --- |
| `space-lock.json` is not part of the package; the signed manifest is the single source. `alexandriac` may still write it as informative output | [code] |
| Slot obligations and gates move from `profile/slots.json` into a `slots` field of the manifest credential (schema A.7) | [change] |
| Manifest `profiles` is required when the space has an `odrl` slot; `AGREEMENT_PROFILE_MISMATCH` compares against it | [change] (schema) |
| Sync order: listing → freshness → continuity → packages → dates; each version's dates are checked with the lifecycle of its own manifest | [code] |
| Manifest role enum: the profile JSON-LD context is published with role `context` (not `other`) | [change] |

## 4. Identity and URLs

| Decision | Status |
| --- | --- |
| `space.id` is fixed by the first release of a namespace; changing it is an `evolution` error | [change] |
| `space.base_url` on the hub origin must equal `{hub}/pub/{ns}`; other origins are free (`SPACE_BASE_URL_MISMATCH`, error) | [code] (uncommitted) |
| Hub serves profile artefacts: `profile.base_url` on the hub origin must be `{hub}/pub/{ns}/profiles/odrl/{token}`; unversioned paths 303 to the head in force, versioned paths (`…/{profileVersion}/…`) 303 to the release holding that profile version; console template updated | [change] |
| `GET /pub/{ns}` redirects to the ODRL profile context of the head (prefer slot `odrl`) | [change] |
| Slugs `packages` and `blobs` are reserved next to `_vhub` (`NS_SLUG_INVALID`) | [change] |

## 5. Profile language evolution

| Decision | Status |
| --- | --- |
| `profile.version` may be omitted and inherits `space.version`; internal bindings take no version range (or exactly the bundle version) | [change] |
| Unbound OdrlProfiles are an error (`PROFILE_UNBOUND`); retiring a term requires a previous release that deprecates it | [code] |
| `:validate` returns `suggested_version`, `required_bump`, `bump_reasons` normatively, with terms in the A.5 context | [change] (context) |
| Explicit `profile.term_prefix`, required when `namespaces` has more than one prefix | [change] |
| Remove from the language: `extra_turtle`, right-operand value aliases in `context.jsonld`, `enforcement` (Cedar), gates `pdp_load` and `credential_presentation` | [change] |
| `scheme` becomes compile-time sugar: new term field `in_scheme`; the compiler expands `scheme` to the member list (`sh:in` / `enum`). Adding a member is MINOR, removing one is MAJOR | [change] |
| Versions `0.x` are forbidden for `space.version` and `profile.version` (first release is ≥ 1.0.0); fixtures and examples move to 1.x | [change] |
| Pre-release and build versions are allowed in releases, with normal SemVer precedence | [code] |

**Evolution (bump) table changes**

| Change | 0.3.0 code | 0.4 |
| --- | --- | --- |
| Space `lifecycle`, `operator`, `base_url` | MINOR | MINOR (confirmed) |
| Gate added to a mandatory binding | MAJOR | MAJOR (confirmed) |
| Adopted term removed | MAJOR | MAJOR (confirmed) |
| Profile `base_url` changed (moves the context URL) | MINOR | **MAJOR** |
| Obligation lowered from mandatory | MAJOR | **MINOR** |
| Obligation raised | MAJOR always | **MAJOR only when it becomes mandatory**; optional→recommended is MINOR |
| `included_in` / `subclass_of` of an own term changed | MINOR | **Error**: a new meaning needs a new IRI (PD10) |
| Vendored binding keeps its version but file digests differ from the previous release | not checked | **Error** in `evolution` |

## 6. Trust

| Decision | Status |
| --- | --- |
| `did:web` in production; `did:key` only in Laboratory mode (no rotation) | [spec] |
| The Hub serves its DID document at `/.well-known/did.json`, generated from its published keys | [change] |
| Rotated keys stay in `assertionMethod` while any version they signed can appear in a listing or is retained; only compromised keys are removed | [change] |
| A.5 context: `iss` and `sub` move into a type-scoped context of `Steward` | [change] |
| Namespace events readable by stewards of the namespace only | [code] |
| No four-eyes rule (any steward may propose and approve) | [code] |

## 7. SHACL

| Decision | Status |
| --- | --- |
| Edge Client MUST execute `shacl` artefacts; `shacl: off\|warn\|enforce` is only an operator rollout setting | [change] |
| Conformance requires full SHACL Core; compiler rejects shapes using `sh:sparql`, `sh:rule`, `sh:js` | [change] |
| Compiler `artifacts` phase checks JSON Schema ↔ SHACL parity with generated valid/invalid examples per signature | [change] |
| `dsp_message` keeps JSON Schema only in v1 | [code] |
| Implementation: goRDFlib after a 1–2 day spike; requires json-gold v0.9.1 (drop the trustbloc fork) and DP-1 allow-list update | [change] |

## 8. Lifecycle and client

| Decision | Status |
| --- | --- |
| An outgoing version stays in `versions[]` until `enforced_from + lease_margin + clock_skew` (fixes onboarding/sync inside the lease) | [change] |
| Catalog audit is passive only | [code] |
| Agreements are kept indefinitely in v1 (open item in future work) | [code] |

## 9. Conformance

| Decision | Status |
| --- | --- |
| Two closed code catalogs, one per document; each code has one owner and one negative case; `LIFECYCLE_*` move to the language catalog | [change] |
| `POC_*` codes: `BUNDLE_WITHOUT_SPACE` and `SPACE_BASE_URL_MISMATCH` enter the catalog; `POC_N1..N5` stay in Laboratory mode; `POC_EVAL_UNSUPPORTED_ROLE` disappears | [change] |
| Conformance suite = language-neutral data corpus (drafts, messages, instants, expected outputs) plus the Go runner as one implementation | [change] |

## 10. Future work (non-blocking)

- Hub key compromise and root of trust above the DID document (threshold signatures, space root).
- Deletion and expiry of registered agreements; release of retained packages.
- Vendored profiles per namespace instead of the global server directory.
- Cedar projection (`enforcement`) if a PDP integration returns.
