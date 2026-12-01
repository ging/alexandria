# Profile Language — Specification 0.4

| Field | Value |
| --- | --- |
| Document | Profile Language and Artefact Generation (`alexandria.profiles/v1`) |
| Version | 0.4.0 |
| Date | 2026-12-01 |
| Status | Candidate |
| Companion document | *Vocabulary Hub — Specification 0.4* (distribution, lifecycle, edge validation) |
| Normative files | `internal/dsl/schema.json` (served as `spec/schemas/profile-language.schema.json`), `spec/catalogs/language-codes.tsv`, the ODRL 2.2 vocabulary copy |
| Change log | [Changes from earlier revisions](#changes-from-earlier-revisions) |

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted as described in BCP 14 when they appear in all capitals. Sections marked *(informative)* and all examples are informative.

---

## Purpose and Scope

A data space is a stack of specifications (ODRL, DCAT, DSP, DCP). Each leaves freedoms; each freedom is a **slot** that the space narrows with a **binding**: which profile applies, in which version, with which obligation and at which validation **gate**. An authority writes that stack in YAML as `OdrlProfile` and `SpaceProfile` documents. Validation artefacts are **generated**, never edited by hand.

| In scope | Out of scope |
| --- | --- |
| Syntax and meaning of `OdrlProfile` and `SpaceProfile` | Distribution, signatures, dates and lifecycle of releases (Vocabulary Hub) |
| Compilation phases and their codes | Edge validation of messages (Vocabulary Hub) |
| Generated artefacts and their content | Behavioural conformance and credential presentation |
| Evolution rules between two releases | Policy decision points (Cedar or similar) |

A **Profile Compiler** conforms when, for every bundle of the conformance corpus, it reports exactly the expected codes and, when there is no error, emits byte-identical artefacts. Output is deterministic: the same sources produce the same bytes.

---

## Documents

### Source Format

Sources are YAML restricted to the JSON data model: no anchors, aliases or tags, no duplicate keys. A source may contain several documents separated by `---`; each starts with `dsl: alexandria.profiles/v1` and a `kind`. A **bundle** is the set of documents compiled together: at most one `SpaceProfile` and the `OdrlProfile`s it binds. A bundle without a `SpaceProfile` compiles profiles only; the Vocabulary Hub always requires one.

Versions are SemVer 2.0.0 with major version ≥ 1. Pre-release and build identifiers are allowed.

### `OdrlProfile`

| Field | Card. | Rule |
| --- | --- | --- |
| `profile.id` | 1 | IRI of the profile; its last path segment is the profile **token** |
| `profile.version` | 0..1 | SemVer ≥ 1.0.0. If omitted inside a bundle with a `SpaceProfile`, it is `space.version`; without a `SpaceProfile` it is required |
| `profile.title`, `profile.description` | 1, 0..1 | Language maps; `en` required |
| `profile.publisher` | 1 | Text |
| `profile.license` | 1 | IRI |
| `profile.base_url` | 1 | Base of the artefact URLs of the profile |
| `profile.term_prefix` | 0..1 | Prefix of `namespaces` that holds the profile's own terms. Required when `namespaces` declares more than one prefix; otherwise the only prefix |
| `namespaces` | 1 | Prefix → IRI. Reserved prefixes (`odrl`, `xsd`, `rdf`, `rdfs`, `owl`, `skos`, `dct`, `sig`, `alx`) cannot be redefined |
| `adopted.<category>` | 0..N | Terms taken from ODRL 2.2 or from another profile of the bundle. Categories: `actions`, `left_operands`, `operators`, `right_operands`, `party_functions`, `asset_relations`. A left operand may carry a `signature` |
| `terms[]` | 0..N | Terms created by the profile |
| `rules.actions`, `rules.left_operands` | 0..1 | `closed` (only listed terms are valid) or `open` |

**Terms**

| Field | Card. | Rule |
| --- | --- | --- |
| `id` | 1 | Local name; the IRI is `term_prefix` + `id` |
| `kind` | 1 | `action`, `left_operand`, `operator`, `right_operand`, `conflict_term`, `party_function`, `asset_relation`, `logical_operand`, `rule_subclass`, `policy_subclass`, `constraint_subclass` |
| `label`, `definition`, `note` | 1, 1, 0..1 | Language maps |
| `included_in` | 0..1 | For actions: the action that includes it (an action without it gets a warning) |
| `subclass_of` | 0..1 | For subclass kinds |
| `in_scheme` | 0..N | For right operands: concept schemes (IRIs or CURIEs) the term belongs to |
| `signature` | 0..1 | For left operands (see [Signatures](#signatures)) |
| `status` | 0..1 | `active` (default), `deprecated` or `retired` |
| `replaced_by` | 0..1 | Term that replaces a deprecated or retired one (a missing one is a warning) |

### `SpaceProfile`

| Field | Card. | Rule |
| --- | --- | --- |
| `space.id` | 1 | Stable IRI of the space |
| `space.version` | 1 | SemVer ≥ 1.0.0; the version of the release |
| `space.title`, `space.description` | 1, 0..1 | Language maps |
| `space.operator` | 1 | IRI of the governing party |
| `space.base_url` | 1 | Base of the space artefact links: `{base_url}/{version}/{path}` |
| `lifecycle` | 0..1 | Lifecycle parameters; names, defaults and invariants are defined by the Vocabulary Hub (`freshness`, `propagation_window`, `min_grace_window`, `grace_window`, `sync_interval`, `clock_skew`, `lease_margin`, `max_concurrent_versions`, `degraded`) |
| `bindings[]` | 1..N | One per slot |

**Bindings**

| Field | Card. | Rule |
| --- | --- | --- |
| `slot` | 1 | `odrl`, `dcat`, `dsp` or `dcp` |
| `profile` | 1 | IRI of the bound profile |
| `source` | 1 | `internal` (an `OdrlProfile` of the bundle; only for slot `odrl`) or `vendored` (a pinned copy of an external specification) |
| `version` | 0..1 | `internal`: omitted, or exactly the profile version in the bundle (`=X.Y.Z`). `vendored`: required, the vendored version identifier (`=2025-1`) |
| `obligation` | 1 | `mandatory`, `recommended` or `optional` |
| `via` | 0..N | Vendored only: intermediate profiles of the `prof:isProfileOf` chain |
| `conformance[]` | 0..N | `{role, applies_to}` with role `json-schema` or `shacl` and gate `dsp_message`, `policy_intake` or `catalog_entry`. A `mandatory` binding needs at least one |

### Signatures

A signature restricts the constraints that use an adopted or created left operand.

| Field | Rule |
| --- | --- |
| `operators` | Required. ODRL operators or operators of the profile |
| `datatype` | An `xsd:` datatype; implies `value_kind: literal` |
| `value_kind` | `literal` or `iri` |
| `values` | Enumeration. CURIEs or IRIs make an IRI enumeration; with `datatype` or `value_kind: literal` it is a literal enumeration |
| `scheme` | IRI enumeration by membership: at compile time it expands to the non-retired right operands created by the same profile that list that scheme in `in_scheme` (`SCHEME_EMPTY` when there is none) |
| `allow_reference` | `rightOperandReference` allowed instead of `rightOperand` |

| Operators | Requirement on the signature |
| --- | --- |
| `lt`, `lteq`, `gt`, `gteq` | An ordered datatype (`xsd:integer`, `xsd:decimal`, `xsd:double`, `xsd:float`, `xsd:date`, `xsd:dateTime`, `xsd:time`; `xsd:duration` gives a warning: partial order) |
| `isA`, `hasPart`, `isPartOf` | `value_kind: iri` |
| `isAnyOf`, `isAllOf`, `isNoneOf` | `rightOperand` may be a list |

### Vendored Profiles

A vendored binding resolves against the Profile Compiler's vendor directory: `<slot>/<version>/vendor.json` plus the files it lists.

```json
{
  "profile": "https://w3id.org/dspace/2025/1",
  "version": "2025-1",
  "is_profile_of": [],
  "artifacts": [
    {"path": "dsp-messages.schema.json", "role": "json-schema", "media_type": "application/schema+json"},
    {"path": "context.jsonld", "role": "context", "media_type": "application/ld+json",
     "url": "https://w3id.org/dspace/2025/1/context.jsonld"}
  ]
}
```

`profile` must equal the binding's `profile`. Vendored SHACL shapes must use SHACL Core only. A vendored version is content-pinned by the evolution phase: the same version with different file digests than in the previous release is an error.

---

## Compilation Phases

The compiler runs five phases in order. A phase runs only if the previous ones produced no error. Findings carry `severity` (`error`, `warning`), `code`, `phase`, `document`, `path` (JSON Pointer) and `line`.

| Phase | Checks |
| --- | --- |
| `syntax` | YAML restricted to the JSON model; validation against the normative schema (unknown fields, types, enumerations, required fields, major version ≥ 1) |
| `structure` | Unique term ids; no term both created and adopted; declared prefixes; `profile.id` is not a namespace; `term_prefix`; signature table; one binding per slot; mandatory bindings have a gate; `via` without cycles; lifecycle invariants |
| `resolution` | Adopted terms exist in ODRL 2.2 or in a bundle profile with the same kind; bindings resolve (internal against the bundle, vendored against the vendor directory); every conformance role has an artefact; every `OdrlProfile` is bound; `scheme` members |
| `evolution` | Against the previous release: required version bump, stable term namespace, stable `space.id`, terms never removed, deprecation before retirement, no change of meaning, vendored content pinned, released versions immutable |
| `artifacts` | Generated outputs: JSON parses, `schema.json` compiles, `context.jsonld` expands offline and each alias expands to its term, Turtle parses, SHACL is Core-only and well formed, JSON Schema and SHACL give the same verdict on the parity corpus, every expected artefact exists, SHACL union without namespace clashes |

The evolution phase needs the sources of the previous release (`sources/draft.yaml` of its package). Without them it checks only what a single bundle allows.

### Evolution Rules

The class of a change follows the set of valid messages M: expanding M is MINOR, restricting it is MAJOR, prose is PATCH, and a change of meaning is forbidden. The required bump is the highest among all changes; a version that bumps less is `VERSION_BUMP_TOO_LOW` and `:validate` reports the suggested version.

| Change | Required |
| --- | --- |
| Profile or space prose (title, description, publisher, labels, definitions, notes, `replaced_by`) | PATCH |
| Term created; adopted term added | MINOR |
| Term deprecated; status otherwise changed (not retirement) | MINOR |
| Term retired (after a release that deprecated it) | MAJOR |
| Term retired without previous deprecation | error `TERM_RETIRED_WITHOUT_DEPRECATION` |
| Term removed from the document | error `TERM_REMOVED` |
| Adopted term removed | MAJOR |
| Kind of a term changed | MAJOR |
| `included_in` or `subclass_of` of a created term changed | error `TERM_MEANING_CHANGED` (a new meaning needs a new IRI) |
| Term namespace (`term_prefix` IRI) changed | error `NAMESPACE_CHANGED` |
| Profile `license` changed | MINOR |
| Profile `base_url` changed (moves the context URL) | MAJOR |
| A vocabulary list closed / opened | MAJOR / MINOR |
| Signature added / removed | MAJOR / MINOR |
| Operator removed / added | MAJOR / MINOR |
| Value (or scheme member) removed / added | MAJOR / MINOR |
| Datatype or value kind changed | MAJOR |
| References forbidden / allowed | MAJOR / MINOR |
| Space `operator`, `base_url` or `lifecycle` changed | MINOR |
| `space.id` changed | error `SPACE_ID_CHANGED` |
| Mandatory binding added / removed | MAJOR |
| Non-mandatory binding added / removed | MINOR |
| Profile of a slot changed | MAJOR |
| Obligation raised to `mandatory` | MAJOR |
| Obligation raised otherwise (optional → recommended) | MINOR |
| Obligation lowered (including from `mandatory`) | MINOR |
| Gate added to a mandatory binding | MAJOR |
| Gates otherwise changed | MINOR |
| Bound profile version moved | the bump of the profile change; going back is MAJOR |
| Vendored version moved | MAJOR |
| Same vendored version with different file digests | error `VENDORED_CONTENT_CHANGED` |
| Same version released with other content | error `PROFILE_VERSION_CHANGED` |

---

## Artefacts

### Per Profile

Written under `profiles/odrl/{token}/{profileVersion}/`.

| File | Package role | Content |
| --- | --- | --- |
| `vocab.ttl` | `other` | Ontology, SKOS collections per kind, created terms in RDF (classes, properties or individuals by kind, `included_in`, `subclass_of`, `skos:inScheme`, status annotations), the concept schemes of the term namespace and reified signatures. Adopted terms are listed as members only |
| `context.jsonld` | `context` (with `url` = `{base_url}/context.jsonld`) | Prefixes of the profile and one alias per created and adopted term except right operands (an alias cannot be used inside `@id`). Terms already defined by the DSP context are not redefined; adopted ODRL terms use their full IRI |
| `shapes.ttl` | `shacl` | Profile declaration; closed action and left-operand lists; core ODRL actions reported as ignored (warning); constraint completeness; deprecated terms (warning); one shape per signature. SHACL Core only; every constraint has a message |
| `schema.json` | `json-schema` | Self-contained Draft 2020-12 schema over the compact `Offer`/`Agreement`: declared profile, actions, logical and atomic constraints, one condition per signature. `$id` = `{base_url}/{profileVersion}/schema.json` |
| `prof.ttl` | `other` | PROF manifest of the profile with one resource descriptor per artefact, linked as `{base_url}/{profileVersion}/{file}` |
| `spec.html` | `other` | Human-readable specification |

`schema.json` and `shapes.ttl` express the same rules and give the same verdict on the expanded graph; the `artifacts` phase checks it.

### Per Space

| File | Package role | Content |
| --- | --- | --- |
| `space/prof.ttl` | `other` | PROF manifest of the space: `isProfileOf` each bound profile, one descriptor per artefact linked as `{space.base_url}/{version}/{path}` |
| `space/shacl-union.ttl` | `other` | SHACL of the mandatory bindings indexed by gate, for external tools |
| `space/spec.html` | `other` | Table of bindings |

Vendored artefacts are copied to `profiles/{slot}/vendored/{version}/{path}` with their role, `url` and the gates of the binding. The package carrying all of these, its manifest and the slots are defined by the Vocabulary Hub.

### Command-Line Compiler (informative)

`alexandriac validate` prints findings and exits 1 on errors; `alexandriac compile -o dir [-vendor dir] [-previous file]… [-previous-lock space-lock.json]` also writes the artefacts. It also writes `space/space-lock.json`, an informative summary of the resolved bindings with the SHA-256 of every artefact; that file is not part of a Hub package. Passing the previous release's lock with `-previous-lock` lets the command line apply the vendored-content check that the Hub applies with the digests of its previous manifest.

---

## Language Catalog

Closed catalog of the codes the Profile Compiler emits. The machine-readable form is `spec/catalogs/language-codes.tsv`; the negative corpus `conformance/corpus/language/` holds, per code, the smallest input that raises it and no other error. `PARITY_MISMATCH` has no case: it guards against a compiler whose own artefacts disagree, which no input of a correct compiler causes. The Hub returns these codes as problems.

| Code | Phase | Severity | Raised when |
| --- | --- | --- | --- |
| `YAML` | syntax | error | Not YAML, or anchors, aliases, tags or duplicate keys |
| `SCHEMA` | syntax | error | The document does not validate against the normative schema (includes major version 0 and removed fields) |
| `TERM_DUP_ID` | structure | error | A term id is repeated |
| `TERM_ADOPTED_COLLISION` | structure | error | A term is both created and adopted, or adopted twice |
| `ALIAS_COLLISION` | structure | error | Two terms share the same compact alias |
| `PREFIX_UNDECLARED` | structure | error | A CURIE uses an undeclared prefix |
| `TERM_PREFIX_REQUIRED` | structure | error | Several prefixes and no `term_prefix`, or `term_prefix` not declared |
| `PROFILE_ID_IS_NAMESPACE` | structure | error | `profile.id` equals a declared namespace |
| `SIG_OPERATOR_TYPE` | structure | error / warning | Operator incompatible with the datatype or value kind (warning for `xsd:duration`) |
| `SIG_OPERATOR_UNKNOWN` | structure | error | Operator neither in ODRL nor in the profile |
| `SIG_VALUE_KIND` | structure | error / warning | Datatype not `xsd:`, or inconsistent with `value_kind`; value that is not a right operand of the profile (warning) |
| `ACTION_INCLUDED_IN_MISSING` | structure | warning | Created action without `included_in` |
| `TERM_NO_REPLACEMENT` | structure | warning | Deprecated or retired term without `replaced_by` |
| `SLOT_DUP` | structure | error | Two bindings for one slot |
| `MANDATORY_UNVERIFIABLE` | structure | error | Mandatory binding without gates (the schema does not require `conformance`, so this phase gives the specific code) |
| `VIA_CYCLE` | structure | error | `via` contains the bound profile |
| `LIFECYCLE_STALENESS_LT_TTL` | structure | error | `max_staleness ≤ ttl` |
| `LIFECYCLE_PROPAGATION` | structure | error | `propagation_window < ttl + lease_margin + 2·clock_skew` |
| `LIFECYCLE_MIN_GRACE` | structure | error | `min_grace_window < propagation_window` |
| `LIFECYCLE_GRACE_TOO_SHORT` | structure | error | `grace_window < min_grace_window` |
| `LIFECYCLE_SYNC_INTERVAL` | structure | error | `sync_interval > ttl / 2` |
| `LIFECYCLE_CLOCK_SKEW` | structure | error | `clock_skew ≤ PT0S` |
| `LIFECYCLE_LEASE` | structure | error | `lease_margin < clock_skew` |
| `LIFECYCLE_MAX_VERSIONS` | structure | error | `max_concurrent_versions < 2` |
| `ADOPTED_UNKNOWN` | resolution | error | Adopted term not in ODRL 2.2 nor in a bundle profile |
| `ADOPTED_KIND_MISMATCH` | resolution | error | Adopted with a kind different from its source |
| `BINDING_UNRESOLVED` | resolution | error | No profile in the bundle or no vendored copy satisfies the binding |
| `BINDING_BASE_MISMATCH` | resolution | error | `internal` outside slot `odrl`; `via` on an internal binding; `via` not matching `is_profile_of` |
| `BINDING_VERSION_MISMATCH` | resolution | error | An internal binding's `version` is not exactly the bundle profile version |
| `ARTIFACT_MISSING` | resolution, artifacts | error | A conformance role has no artefact, or an expected artefact was not emitted |
| `PROFILE_UNBOUND` | resolution | error | An `OdrlProfile` of the bundle is not bound and not adopted from by a bound profile |
| `SCHEME_EMPTY` | resolution | error | A signature `scheme` has no member right operand in the bundle |
| `VERSION_BUMP_TOO_LOW` | evolution | error | The version does not increase enough for the changes |
| `NAMESPACE_CHANGED` | evolution | error | The term namespace changed |
| `SPACE_ID_CHANGED` | evolution | error | `space.id` differs from the previous release |
| `TERM_REMOVED` | evolution | error | A created term disappeared |
| `TERM_RETIRED_WITHOUT_DEPRECATION` | evolution | error | Retired without a previous release deprecating it |
| `TERM_MEANING_CHANGED` | evolution | error | `included_in` or `subclass_of` changed |
| `VENDORED_CONTENT_CHANGED` | evolution | error | Same vendored version, different file digests |
| `PROFILE_VERSION_CHANGED` | evolution | error | A released version is compiled with other content |
| `OUTPUT_INVALID` | artifacts | error | A generated artefact fails its check |
| `SHACL_UNSUPPORTED_FEATURE` | artifacts | error | Shapes (generated or vendored) use SHACL-SPARQL, SHACL-AF or SHACL-JS |
| `PARITY_MISMATCH` | artifacts | error | JSON Schema and SHACL disagree on a parity example |

---

## Changes from Earlier Revisions

- **Phases** are named `syntax`, `structure`, `resolution`, `evolution`, `artifacts` (formerly N1–N5); the finding field is `phase`.
- **Removed:** `extra_turtle`; right-operand value aliases in `context.jsonld`; `enforcement` and the Cedar artefacts; gates `pdp_load` and `credential_presentation`; `lifecycle.conformance_required`. Codes `EXTRA_TURTLE_UNCHECKED`, `ENFORCEMENT_WITHOUT_SIGNATURE`, `SIG_SCHEME_UNSUPPORTED`, `CONFORMANCE_REQUIRED_IGNORED`, `GATE_SHACL_ONLY` and `SHACL_UNION_CONFLICT` disappear (the last one is unreachable once only the `odrl` slot can be internal).
- **Added:** `profile.term_prefix`; term `in_scheme` and compile-time `scheme`; `lifecycle.min_grace_window` in the schema; major version 0 forbidden; internal bindings without ranges; content-pinned vendored copies; stable `space.id`; SHACL Core-only and parity checks.
- **Evolution table:** profile `base_url` change is MAJOR; lowering an obligation is MINOR; raising one is MAJOR only to `mandatory`; changing `included_in`/`subclass_of` is an error.
- **Distribution and lifecycle** (former Part III: `current.json`, key roles, PVP with `change`/`previous`, dates) are removed; the Vocabulary Hub specification governs them.
- **Catalog:** closed, with `LIFECYCLE_*` owned by this document, and a language-neutral negative corpus.
- **Phases:** a phase whose predecessors reported errors does not run; only the findings up to the first failing phase are reported.
