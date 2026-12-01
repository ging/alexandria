# Vocabulary Hub — Specification 0.4

| Field | Value |
| --- | --- |
| Document | Vocabulary Hub: Hub and Edge Client |
| Version | 0.4.0 |
| Date | 2026-12-01 |
| Status | Candidate |
| Replaces | 0.3.0 (2026-11-11) and 0.2.1 (2026-11-09) |
| Companion document | *Profile Language — Specification 0.4* (`alexandria.profiles/v1`) |
| Normative files | `spec/schemas/*.json`, `spec/schemas/context.jsonld`, `spec/catalogs/hub-codes.tsv`, `spec/requirements.tsv` |
| Change log | [Changes from 0.3.0](#changes-from-030) |
| Future work | `docs/internal/spec/future-work.md` |

Conventions used across the document are in [Conventions](#conventions). The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted as described in BCP 14 (RFC 2119, RFC 8174) when, and only when, they appear in all capitals. Sections marked *(informative)* and all examples are informative; everything else is normative.

---

## Problem Statement (informative)

### Shared vocabulary

A data ecosystem needs a common vocabulary so that the messages exchanged between participants mean the same thing to everybody. Without it, a connector may accept or publish policies that other connectors do not implement; the errors cascade and the ecosystem converges on an implicit standard that nobody wrote down. Today there is no management at all: vocabulary convergence depends on operators following rules by hand, and nothing is validated.

IDS-RAM calls the missing piece a *Vocabulary Hub*: a central repository of the valid vocabularies of an ecosystem. In a data space five families of RDF vocabularies need it:

- catalogs and catalog profiles (DCAT, DCAT-AP, GeoDCAT and their extensions);
- policies for access to data systems, data usage, contract negotiation and transfer (ODRL and its profiles);
- profiles of the Dataspace Protocol (DSP);
- profiles of the Decentralized Claims Protocol (DCP);
- allowed data schemas, agreed by providers or by standards.

**Goal.** Users create and publish vocabularies; other users access the artefacts. **Acceptance.** A user publishes a draft; the result is reachable through a URL and is secure, immutable and machine-verifiable.

### Homogeneous validation

Even with a shared vocabulary, nothing ensures that connectors apply it the same way. A hub that only *informs* leaves conformance to the good will of each implementer. The hub must therefore publish executable validators — JSON Schema for JSON messages, SHACL for RDF graphs, JSON-LD contexts for the serialisation — that every receiver applies to the same set of messages: catalog exchanges (DCAT shapes), ODRL policies in catalogs and negotiations (ODRL profile shapes), and negotiation and transfer messages.

**Goal.** The hub generates the validation artefacts centrally; clients verify them and validate messages with them. **Acceptance.** Any client fetches the artefacts from a URL, verifies them and uses them to validate messages.

### Existing artefacts are blind to semantics

DSP messages are already validated with JSON Schema in some deployments. A JSON Schema checks the shape of a message but not the meaning of its terms: a contract request whose policy uses an action no participant implements, or a constraint whose left operand belongs to no agreed profile, is structurally valid and passes. The error surfaces later, inside the connector, where it is expensive and inconsistent across implementations. Closing this gap is the reason the hub publishes SHACL shapes over the expanded JSON-LD graph next to the JSON Schemas, and why the Edge Client must execute them.

### Existing connectors are not modified

Many connectors already exist and will not be changed. Validation therefore happens outside them: an Edge Client deployed as a layer-7 sidecar — a reverse proxy, or an authorisation service called by an existing proxy — applies the validators under filtering rules, issues a verdict and enforces it. **Acceptance.** A client receiving requests as an L7 proxy applies the validators correctly and predictably.

### Profiles change

Actions are added, deprecated and replaced; a profile may be replaced by another. Semantics are not immutable, but each version of them is. Changing a validator at the edge is simple per message — the next message passes or not — but receivers (Rx) synchronise by pull at discrete intervals and transmitters (Tx) migrate at their own pace, so the change cannot be synchronous. The system manages the conflict instead, following a bounded reading of Postel's law (tolerance only for a limited time, RFC 9413) and the Parallel Change pattern (expand, migrate, contract).

For a version V let M(V) be the set of messages valid under V. A conflict happens when a Tx emits m ∈ M(Tx) and m ∉ M(Rx). Consecutive versions overlap during a bounded *interchange grace window*: from `new_content_from` receivers accept M(V) ∪ M(V+1) and transmitters may start emitting M(V+1); from `enforced_from` receivers accept only M(V+1). The dates are absolute and published by the hub, never relative to when each receiver downloaded the version.

| Instant t | m ∈ M(V) ∩ M(V+1) | m ∈ M(V) \ M(V+1) | m ∈ M(V+1) \ M(V) |
| --- | --- | --- | --- |
| t < `new_content_from` | ok | ok | reject |
| `new_content_from` ≤ t < `enforced_from` | ok | warning | ok |
| t ≥ `enforced_from` | ok | reject | ok |

Every change decomposes into an expansion followed by a restriction (`M(V) → M(V) ∪ M(V+1) → M(V+1)`):

| Case | Expand | Contract | Grace window |
| --- | --- | --- | --- |
| Expansion: M(V) ⊂ M(V+1) | real | trivial | propagation only |
| Restriction: M(V+1) ⊂ M(V) | trivial | real | full |
| Substitution: overlapping sets | real | real | full |
| Rupture: disjoint sets | real | real | full, Tx switch at once |
| Same messages, new meaning | — | — | forbidden: a new meaning needs a new IRI |

If a new version arrives during a grace window, windows overlap. The accepted set at t is A(t) = ⋃ { M(Vi) : Vi in force at t }, with monotonic enforcement dates and at most N versions in force.

Clocks of receivers have a bounded skew δ, absorbed by a lease margin towards tolerance: receivers expand at `new_content_from − L` and contract at `enforced_from + L`. Rejections are therefore predictable; the only divergence between receivers is accepting a message during at most 2L around each boundary. A receiver that cannot synchronise within the validity of its metadata fails closed.

**Goal.** A single schedule published by the hub, a grace window bounded in time and in number of versions in force. **Acceptance.** After version V+1 is published, every receiver applies the same sequence ok → warning → reject at the same instants, and no message from a transmitter that follows the schedule is rejected during migration.

### Objects at rest

Edge validation covers messages in transit, not offers, policies and agreements accepted earlier. Revalidating them against later versions would be retroactive; never checking them would allow retired semantics forever. Two questions are separated: *is it well formed?* (answered once, at creation, against the version then in force) and *can it still be used?* (answered at each use from the state of that version). An object is never revalidated against a later version. Offers and catalogs are re-emitted and validated as new messages; ongoing negotiations are validated message by message; agreements are pinned by the Edge Client to the version under which they were concluded, and their transfers are admitted according to the state of that version. The hub keeps serving every version that a registered agreement references.

**Acceptance.** After a version that restricts terms is published, earlier agreements stay usable while their version is not revoked; once it is revoked, their transfers are denied deterministically with an explicit reason.

---

## Design Principles

| Name | Principle | Problem |
| --- | --- | --- |
| `single-source` | The Hub is the only source of truth for the valid profiles of a namespace. | Shared vocabulary |
| `immutable-verifiable` | Every published version is immutable, content-addressed, signed and machine-verifiable; the Hub is append-only. | Shared vocabulary, homogeneous validation |
| `normative-hub` | The Hub publishes executable validators (JSON Schema, SHACL, JSON-LD contexts), not only documentation. | Homogeneous validation, semantic blindness |
| `edge-validation` | Validation happens at the edge, in an L7 sidecar, without modifying connectors. | Unmodified connectors |
| `determinism` | The same message at the same instant gets the same verdict in every receiver, up to the bounded clock skew. | Unmodified connectors, profiles change |
| `no-synchrony` | Every version change is expand → migrate → contract; rejections caused by a version change happen only at contract. | Profiles change |
| `central-schedule` | Version dates are published by the Hub in signed records; receivers never decide dates. | Profiles change, objects at rest |
| `bounded-tolerance` | The grace window is bounded in time and in number of versions in force. | Profiles change |
| `fail-closed` | A receiver with expired metadata does not keep validating with stale knowledge: it denies. | Profiles change |
| `stable-meaning` | A published term never changes meaning; a new meaning needs a new IRI. | Profiles change |
| `no-retroactivity` | An object is validated once, against the version in force when created; its later usability depends on the state of that version. | Objects at rest |
| `retention` | A version is served as long as a registered agreement references it. | Objects at rest |

---

## System

### Conventions

- **Instants** are RFC 3339 in UTC with suffix `Z` and second precision. Intervals are half-open: [a, b) includes a and excludes b.
- **Durations** are ISO 8601 (`P30D`, `PT6H`).
- **Versions** are SemVer 2.0.0 ordered by SemVer precedence. Major version 0 is not allowed (see *Profile Language*). Pre-release and build identifiers are allowed.
- **Signed documents** are W3C Verifiable Credentials 2.0 secured with a Data Integrity proof using the `eddsa-jcs-2022` cryptosuite (RFC 8785 JCS, SHA-256, Ed25519).
- **Package identifiers** are `ni:///sha-256;<base64url>` (RFC 6920) of the manifest bytes. In URLs the base64url value without padding is used.
- **Requirement identifiers** are `REQ-<AREA>-NNN` with area `SYS`, `HUB`, `CLI` or `DOC`. They are stable: never renumbered nor reused. A withdrawn requirement keeps its number with status *withdrawn*. Each requirement has an acceptance test `T-<AREA>-NNN` with the same number.
- **Invariant identifiers** are semantic slugs (`date.monotonic`, `sync.fresh`). Each invariant names the code it raises.
- **Codes** are `UPPER_SNAKE_CASE`. Each belongs to exactly one closed catalog: this document's (*Hub catalog*) or the *Profile Language* catalog. Each has one minimal negative case.
- **Problem types** are `https://w3id.org/alexandria-vhub/problems#<CODE>` (RFC 9457).
- **Base IRIs.** The vocabulary and context of this specification live under `https://w3id.org/alexandria-vhub/`. Until that namespace is registered on w3id.org, a Hub serves the same bytes at `{hub}/pub/_vhub/v1/` (self-hosted mode).

### Conformance classes

| Class | Subject | Conforms when it… |
| --- | --- | --- |
| Hub | Implementation of the Hub | meets every `REQ-HUB-*` and every `REQ-SYS-*` naming the Hub, passes their tests and the negative cases of the codes it emits, and embeds a Profile Compiler conforming to *Profile Language 0.4* |
| Edge Client | Implementation of the Edge Client | meets every `REQ-CLI-*` and every `REQ-SYS-*` naming the Edge Client, in both modes (`proxy`, `validator`), and passes the corresponding tests and negative cases |
| Documents | Version listing, version record, manifest, client configuration, rule set and `vhub.verdict` events | validate against their schema and meet the `REQ-DOC-*` |

Stewards, administrators and operators are not conformance classes. What the system needs from them is stated as deployment preconditions; when one does not hold, the guarantees that depend on it do not apply.

| Precondition | Statement | Guarantees that depend on it |
| --- | --- | --- |
| `pre.clocks` | Hub and Edge Client clocks follow a common UTC source within `lifecycle.clock_skew`. | REQ-SYS-001, lease margin |
| `pre.trust-delivery` | The Hub URL, its DID and the namespace slug reach the operator out of band before onboarding. | REQ-CLI-004, REQ-CLI-024 |
| `pre.ingress` | All incoming DSP traffic of the connector passes through the `dsp-ingress` listener (or the proxy that calls the client in `validator` mode). | REQ-SYS-003 |
| `pre.egress` | On the provider side, outgoing `ContractAgreementMessage`s pass through `dsp-egress`. | REQ-CLI-015 |
| `pre.did-web` | In production the Hub DID is `did:web`, its TLS certificate is valid and its DNS is not compromised. | REQ-CLI-024, REQ-HUB-032 |

### Precedence

1. If they disagree, the normative schema files win, then tables, then pseudocode, then prose, then examples.
2. For drafts, artefacts and compiler codes, *Profile Language 0.4* wins; this document only adds what it states about the Hub context.

### Dependencies

**Normative**

| Reference | Version | Used for |
| --- | --- | --- |
| Profile Language | 0.4 (`alexandria.profiles/v1`) | Drafts, compilation, artefacts, compiler codes, `lifecycle` parameters |
| Dataspace Protocol | 2025-1, HTTPS bindings | Routes, message types, error messages |
| BCP 14 | RFC 2119, RFC 8174 | Key words |
| RFC 3339 | — | Instants |
| RFC 8785 (JCS) | — | Canonical bytes for proofs |
| RFC 6920 | — | Package identifiers |
| RFC 9457 | — | Problem details |
| RFC 9651 | — | `VHub-Verdict` header |
| RFC 9110 | — | HTTP semantics |
| RFC 8246 | — | `immutable` cache directive |
| RFC 6901 | — | JSON Pointer in rules |
| RFC 9068 | — | JWT access tokens |
| JSON Schema | Draft 2020-12 | Documents and artefacts |
| JSON-LD | 1.1 | Responses and message expansion |
| SHACL | 1.0 Core (W3C Rec. 2017) | Graph validation |
| VC Data Model | 2.0 | Signed documents |
| VC Data Integrity, `eddsa-jcs-2022` | W3C Rec. | Proofs |
| DID Core | 1.0 | DID documents |
| did:web | version current on the date of this document | Hub DID in production |
| OpenID Connect Discovery | 1.0 | Issuer metadata and JWKS |

**Informative:** IDS-RAM 4; Parallel Change (D. Sato); RFC 9413; Gilbert and Lynch (2002) on CAP; Abadi (2012) on PACELC.

### Terminology

| Term | Definition |
| --- | --- |
| Namespace | Isolated tenant of a Hub, identified by a slug and by the IRI `{hub}/v1/namespaces/{slug}`. It holds stewards, vocabularies, drafts, candidates and the releases of one space. |
| Space | Data space described by the `SpaceProfile` released in a namespace. Its `space.id` is fixed by the first release of the namespace. |
| Version | A release of the `SpaceProfile` of a namespace. It is the unit of dates and of activation. The version of an `OdrlProfile` is always called *profile version*. |
| Package | The set of files of a version, described by its signed manifest and identified by the `ni:` of the manifest. |
| Version record | Signed credential with the dates of one version. |
| Version listing | Signed credential with the records a client needs to compute V_t. |
| Reference instant | UTC time by the Hub clock. Defines version states. |
| Local instant | Time by an Edge Client clock. Defines the set in force. |
| Version in force | Version against which new messages are accepted at an instant. |
| Set in force V_t | Versions in force at t, ordered from highest to lowest. |
| Head | The highest version of V_t. |
| Grace window | Interval during which a version and its successor are both in force. |
| Gate | Validation point identified by an `applies_to` value (`dsp_message`, `policy_intake`, `catalog_entry`) or by the client gate `agreement_admission`. |
| Classification | Result of one gate for one message: `ok`, `warning` or `violation`. |
| Action | What the Edge Client does with the message: `forward`, `forward-notice` or `reject`. |
| Mode | Per-rule setting: `observe`, `shadow` or `enforce`. |
| Lease margin L | Value of `lifecycle.lease_margin`. |

### Lifecycle Parameters

This table is the only place where defaults are defined. Parameters live in `SpaceProfile.lifecycle`; the Hub may configure server-wide defaults that a `SpaceProfile` overrides. The invariants are checked by the Profile Compiler in its `structure` phase and their codes belong to the Profile Language catalog.

| Parameter | Type | Default | Constraint | Code |
| --- | --- | --- | --- | --- |
| `freshness.ttl` | duration | `PT24H` | — | — |
| `freshness.max_staleness` | duration | `P7D` | `> freshness.ttl` | `LIFECYCLE_STALENESS_LT_TTL` |
| `propagation_window` | duration | `P2D` | `≥ freshness.ttl + lease_margin + 2·clock_skew` | `LIFECYCLE_PROPAGATION` |
| `min_grace_window` | duration | `P7D` | `≥ propagation_window` | `LIFECYCLE_MIN_GRACE` |
| `grace_window` | duration | `P30D` | `≥ min_grace_window` | `LIFECYCLE_GRACE_TOO_SHORT` |
| `sync_interval` | duration | `PT6H` | `≤ freshness.ttl / 2` | `LIFECYCLE_SYNC_INTERVAL` |
| `clock_skew` | duration | `PT5S` | `> PT0S` | `LIFECYCLE_CLOCK_SKEW` |
| `lease_margin` | duration | `PT10S` | `≥ clock_skew` | `LIFECYCLE_LEASE` |
| `max_concurrent_versions` | integer | `4` | `≥ 2` | `LIFECYCLE_MAX_VERSIONS` |
| `degraded.<gate>` | `continue` or `reject` | `continue` | gate ∈ {`dsp_message`, `policy_intake`, `catalog_entry`, `agreement_admission`} | — |

**Why `propagation_window` has that bound (informative).** A client considers a listing valid while its clock is before `validUntil`; with skew δ its document at real time T satisfies `validFrom > T − δ − ttl`. It starts accepting a new version at local `new_content_from − L`, real time at the earliest `new_content_from − L − δ`. For it to hold a listing issued after the publication instant P then, `new_content_from − L − 2δ − ttl ≥ P`; since `new_content_from = P + propagation_window`, the condition is `propagation_window ≥ ttl + L + 2δ`.

**Partitions (informative).** A client partitioned from the Hub after its last good sync T_s stays consistent until T_s + `propagation_window` (no version it ignores can enter into force before), stays available but may diverge until T_s + `ttl` + `max_staleness`, and then fails closed. Strict consistency requires `ttl + max_staleness ≤ propagation_window`.

### System Requirements

| ID | Subject | Requirement | Realised by | Principle |
| --- | --- | --- | --- | --- |
| REQ-SYS-001 | Edge Client | Two conforming Edge Clients with the same configuration, rule set, verified packages and version listing MUST produce the same classification, action and codes for every (message, local instant). | REQ-CLI-009, 011, 012, 016, 030 | `determinism` |
| REQ-SYS-002 | Edge Client | An Edge Client in `Active` or `Transition` MUST NOT make any network request to decide on a message. | REQ-CLI-010, 011 | `immutable-verifiable` |
| REQ-SYS-003 | Edge Client | Integration with the connector MUST be network configuration only. Forwarded bodies MUST be byte-identical. | REQ-CLI-014 | `edge-validation` |
| REQ-SYS-004 | Hub, Edge Client | The dates that decide validity MUST be those published in the version records and the version listing; the Edge Client MUST NOT derive dates from any other source. | REQ-HUB-005, 007, REQ-CLI-009 | `central-schedule` |
| REQ-SYS-005 | Hub | Bytes served for an `ni:` or a versioned route MUST never change. | REQ-HUB-011, 013 | `immutable-verifiable` |
| REQ-SYS-006 | Hub, Edge Client | A version referenced by a registered agreement MUST remain obtainable: the Hub serves it indefinitely and the Edge Client keeps its package. | REQ-HUB-013, REQ-CLI-017 | `retention` |
| REQ-SYS-007 | Hub, Edge Client | Every version change MUST go through expand → migrate → contract. A `reject` caused by a version change can only happen after the successor's `enforced_from` plus L, and a breaking version always coexists at least `min_grace_window`. | REQ-HUB-005, 009, REQ-CLI-009, 011 | `no-synchrony`, `bounded-tolerance` |
| REQ-SYS-008 | Edge Client | Without valid freshness for more than `max_staleness`, an Edge Client MUST reject every message in gates in `enforce`. | REQ-CLI-008, 018 | `fail-closed` |
| REQ-SYS-009 | Hub, Edge Client | Every record, listing and manifest MUST carry a proof verifiable with a key published in the Hub DID document under `assertionMethod`. The Edge Client MUST NOT use dates, listings or packages whose proof does not verify. | REQ-HUB-010, 015, 032, 033, REQ-CLI-024 | `immutable-verifiable` |
| REQ-SYS-010 | Hub | No namespace operation reads or modifies another namespace. | REQ-HUB-024 | `single-source` |

### Flows

Flow steps are normative only through the requirements they cite; diagrams are informative.

**Onboarding.** The operator receives the Hub URL, the Hub DID and the namespace slug (`pre.trust-delivery`) and configures the Edge Client. The client checks its configuration (REQ-CLI-001), loads or seeds its rule set (REQ-CLI-031), obtains the version listing and the packages of `versions[]`, verifies them (REQ-CLI-004 to 007, 024, 034) and moves to `Active` or `Transition` on the first complete verification.

**Authoring and release.**

```mermaid
sequenceDiagram
    autonumber
    participant St as Steward
    participant Hub
    St->>Hub: POST/PUT /v1/namespaces/{ns}/drafts (If-Match on PUT)
    Hub-->>St: 201/200 or problem+json (syntax, structure, resolution)
    St->>Hub: POST …/drafts/{id}:validate
    Hub-->>St: report: findings, class, suggested version
    St->>Hub: POST …/drafts/{id}:propose
    Hub->>Hub: all compiler phases, diff, class, planned dates
    Hub-->>St: 201 frozen candidate
    St->>Hub: POST …/candidates/{id}:approve
    Hub->>Hub: date invariants, sign manifest, persist blobs and release
    Hub->>Hub: issue version listing (published_at = validFrom)
    Hub-->>St: 201 signed version record
```

**Synchronisation.** Every `sync_interval` the Edge Client fetches the listing, checks it (`sync.*`), fetches and verifies the packages it does not know (`package.*`), checks the dates (`sync.dates-valid`) and recomputes its state.

**DSP validation.** A message reaching a listener selects a rule (REQ-CLI-030); each gate of the rule is classified (REQ-CLI-011); the combined action is applied (REQ-CLI-012) and the response follows REQ-CLI-013. **Management validation** is the same over `mgmt-ingress`, rejecting with `422 application/problem+json`.

**Agreement and transfer.** The provider's `ContractAgreementMessage` crosses `dsp-egress` of the provider client and `dsp-ingress` of the consumer client; each registers the agreement (REQ-CLI-015). A later `TransferRequestMessage` is classified by `dsp_message` and `agreement_admission` (REQ-CLI-016).

**Version transition.** Not a message exchange: the evolution of V_t defined in [Version States](#version-states) and [Set in Force](#set-in-force).

**Passive audit.** When a new version is verified, the client re-classifies the latest catalog responses it observed (REQ-CLI-023).

**Revocation.** A steward revokes a version; the Hub issues a new listing in which the record carries `revoked_from`; clients emit `AGREEMENT_REVOCATION_SCHEDULED` for each affected agreement and from `revoked_from + L` deny their transfers.

**Key rotation.** The Hub adds the new key to its DID document, then signs with it, and keeps the previous key published (REQ-HUB-032, 033). The first document with the new verification method does not verify against a client's cache; the client resolves the DID once and verifies it (REQ-CLI-024, `DID_KEY_ROTATED`).

---

## Hub

### Contract

| | |
| --- | --- |
| Inputs | Drafts (`OdrlProfile` and `SpaceProfile` bundles), vocabularies, steward decisions (propose, approve, reject, revoke), administrator decisions (namespaces, stewards), its signing keys, vendored profiles in its vendor directory |
| Outputs | Packages; signed version records, listings and manifests; DID document; events; `/v1` and `/pub` responses |
| Release precondition | The candidate passes every compiler phase and the date invariants |
| Release postcondition | The package is reachable under `/pub` and a signed listing includes the version with its dates |
| Not done | Deciding on messages at runtime (REQ-SYS-002) |

### Namespaces

A namespace is created by an administrator with a slug matching `^[a-z0-9][a-z0-9-]{1,62}$`. Slugs are unique and immutable. The slugs `_vhub`, `packages` and `blobs` are reserved because they collide with fixed `/pub` routes; requesting one is `NS_SLUG_INVALID`. Namespaces are isolated: each has its own stewards, vocabularies, drafts, candidates, releases, revocations, listing sequence and events.

### Authentication

`/v1` operations that are not public require an OAuth 2.0 bearer access token (RFC 9068). Tokens are checked in this order; the first failing check gives `API_UNAUTHENTICATED` (401):

| Invariant | Check |
| --- | --- |
| `token.form` | The token is a JWT signed with an allowed asymmetric algorithm and its `typ` is `at+jwt`. |
| `token.issuer` | `iss` is a configured issuer; its keys are obtained by OpenID Connect Discovery. |
| `token.signature` | The signature verifies with a key of the issuer's JWKS (one refresh on an unknown `kid`). |
| `token.audience` | `aud` contains the configured audience. |
| `token.time` | The token is within `nbf`/`exp`, with the configured skew. |

A principal is identified by (`iss`, `sub`). It is an administrator when its token carries the configured admin claim value. Stewardship is per namespace and is evaluated on every request, so a removal takes effect at once.

### Authorisation

| Operation | Anonymous | Authenticated | Steward of ns | Administrator |
| --- | --- | --- | --- | --- |
| Public reads: version listing and records, `/pub`, DID document, list namespaces, get namespace | yes | yes | yes | yes |
| Create namespaces; assign and remove stewards; global events | 401 | 403 | 403 | yes |
| List the stewards of ns | 401 | 403 | yes | yes |
| Vocabularies, drafts, candidates, revocations and events of ns | 401 | 403 | yes | 403 unless also steward |

A denied authenticated request is `API_FORBIDDEN_ROLE` (403). Any steward of a namespace may propose and approve candidates of that namespace; this specification defines no four-eyes rule.

### Vocabularies

A namespace holds named vocabularies (`^[a-z0-9][a-z0-9-]{0,62}$`). A vocabulary has a `kind`, a media type (`text/turtle`, `application/ld+json`, `application/schema+json`, …), optional `title` and `description`, and an append-only list of revisions numbered from 1.

| Kind | Content |
| --- | --- |
| `hosted` | Uploaded by a steward with `PUT …/vocabularies/{name}/content`. |
| `proxy` | Fetched from an `upstream` HTTPS URL only on creation and on `:refresh`, never when serving `/pub`. Upstream hosts are restricted by the Hub allow-list. |

Content is parsed according to the media type and limited in size. Uploading or refreshing bytes identical to the latest revision creates no new revision. Revision *n* is served at `/pub/{ns}/vocab/{name}/r/{n}`; `/pub/{ns}/vocab/{name}` answers 303 to the latest revision. A proxy revision is served with `Link: <upstream>; rel="via"`. The Profile Compiler resolves IRIs of a draft against the namespace vocabularies.

### Drafts and Candidates

A draft is a YAML stream with exactly one `SpaceProfile` and the `OdrlProfile`s it binds (`BUNDLE_WITHOUT_SPACE` otherwise). Creating and replacing a draft runs the compiler phases `syntax`, `structure` and `resolution`; `:validate` runs every phase without effects and returns a report; `:propose` runs every phase and freezes a candidate.

In the Hub context the compiler also applies these checks; they need the namespace and belong to this document's catalog:

| Invariant | Rule | Code |
| --- | --- | --- |
| `hub.bundle` | The draft contains exactly one `SpaceProfile`. | `BUNDLE_WITHOUT_SPACE` |
| `hub.space-base-url` | If `space.base_url` has the Hub origin (scheme, host and port), it equals `{hub}/pub/{ns}`. | `SPACE_BASE_URL_MISMATCH` |
| `hub.profile-base-url` | If an `OdrlProfile`'s `profile.base_url` has the Hub origin, it equals `{hub}/pub/{ns}/profiles/odrl/{token}`, where `{token}` is the last path segment of `profile.id`. | `PROFILE_BASE_URL_MISMATCH` |

Other origins are free: an authority may publish under its own domain or a w3id IRI.

**Validation report.** `:validate` answers 200 with `valid`, `class` (when valid), `findings[]` and, when the draft does not raise its version enough relative to the latest release, `suggested_version`, `required_bump` (`PATCH`, `MINOR` or `MAJOR`) and `bump_reasons[]`, computed by the evolution rules of the Profile Language.

**Candidates.** A candidate is immutable: later draft edits do not change its artefacts, diff, class or planned dates. Its state is `open`, `approved` or `rejected`; `:approve` and `:reject` apply only to `open` (`API_INVALID_STATE` otherwise). The candidate lists its files and serves them at `…/candidates/{id}/files/{path}` for review before approval. Planned dates use P = the proposal instant; the definitive ones come from approval.

**Class.** `initial` if the namespace has no release; otherwise `breaking` if the major version increases and `compatible` if not. A version not greater than every published one is rejected (`VERSION_BUMP_TOO_LOW`).

### Release

`:approve` runs these steps in order. If any of steps 1–3 fails nothing becomes visible under `/pub` nor in the listing, the candidate stays `open`, the event `release.aborted` is recorded and the answer is the step's code or `RELEASE_ABORTED`.

1. Compute the dates ([Dates](#dates)) and check the approval invariants.
2. Check that the active signing key is published under `assertionMethod` of the Hub DID document (`SIGNER_KEY_NOT_PUBLISHED`), then sign the manifest and the version record.
3. Persist blobs, the release row and the approval decision atomically.
4. Issue a version listing that includes the version, with `validFrom` = P. A failure here leaves the release stored; the Hub issues the listing on its next scheduled pass.

### Dates

X is the version being published; P is the `validFrom` of the first listing that includes X; `pw` is `propagation_window`; Y is the greatest published version lower than X without `revoked_from`.

`published_at(X) = P`. The other dates follow this exhaustive table, with the optional `grace_window` of the approval body:

| Class | `grace_window` on approval | `new_content_from` | `enforced_from` |
| --- | --- | --- | --- |
| `initial` | absent | P | P |
| `initial` or `compatible` | present | — | error `DATES_GRACE_ON_COMPATIBLE` |
| `compatible` | absent | P + pw | max(P + pw, `enforced_from(Y)`) |
| `breaking` | absent | P + pw | P + pw + `lifecycle.grace_window` |
| `breaking` | ≥ `min_grace_window` | P + pw | P + pw + `grace_window` |
| `breaking` | < `min_grace_window` | — | error `DATES_GRACE_TOO_SHORT` |

An initial version is in force on publication because no earlier version exists that it could restrict. A compatible version published during an open grace window inherits its end and neither shortens nor closes it (informative).

**Approval invariants**

| Invariant | Rule | Code |
| --- | --- | --- |
| `date.monotonic` | `enforced_from(X) ≥ enforced_from(Y)` for every published Y < X without `revoked_from`. | `DATES_NON_MONOTONIC` |
| `date.max-versions` | At `new_content_from(X)`, counting X, at most `max_concurrent_versions` versions are in force. | `DATES_TOO_MANY_VERSIONS` |

**Revocation.** A steward revokes version V at instant R with a mandatory `justification` and an optional `revoked_from`; if absent, `revoked_from = R + pw`.

| Invariant | Rule | Code |
| --- | --- | --- |
| `revoke.once` | V has no `revoked_from` yet. | `DATES_ALREADY_REVOKED` |
| `revoke.justified` | `justification` is present and not empty. | `DATES_JUSTIFICATION_REQUIRED` |
| `revoke.notice` | `revoked_from ≥ R + pw`. | `DATES_REVOCATION_TOO_EARLY` |
| `revoke.leaves-head` | With the revocation applied, the set in force at `revoked_from` is not empty. | `DATES_REVOKE_LEAVES_NO_HEAD` |

**Immutability.** Once a date has appeared in an issued record or listing it never changes; the only change ever made to a version's dates is adding `revoked_from`, once.

### Version States

States are defined on the reference instant t. For each version W: `ends(W) = enforced_from(W)` if `revoked_from(W)` is null or later than `enforced_from(W)`; otherwise `ends(W) = ∞` (a version revoked before enforcing does not retire its predecessors).

V is **in force** at t iff `new_content_from(V) ≤ t`, not `revoked_from(V) ≤ t`, and `t < ends(W)` for every published W > V.

The table is evaluated top to bottom; the first matching row applies.

| Condition at t | State | New messages | Registered agreements |
| --- | --- | --- | --- |
| `revoked_from(V) ≤ t` | `Revoked` | no | not usable |
| `t < new_content_from(V)` | `Scheduled` | no | cannot exist |
| V in force and head | `Published` | yes | usable |
| V in force and not head | `Deprecated` | yes, with `warning` | usable |
| not in force; the lowest W > V with `ends(W) ≤ t` is `compatible` | `Superseded` | no | usable |
| not in force; that W is `breaking` | `Retired` | no | usable |

### Signed Documents

Records, listings and manifests share this form (schemas in [Normative Files](#normative-files)):

| Field | Rule |
| --- | --- |
| `@context` | `["https://www.w3.org/ns/credentials/v2", "https://w3id.org/alexandria-vhub/v1"]` |
| `type` | `["VerifiableCredential", "<VersionRecord \| VersionListing \| PackageManifest>"]` |
| `issuer` | The Hub DID. |
| `validFrom` | Issue instant. |
| `validUntil` | Listings only: `validFrom + freshness.ttl`. |
| `credentialSubject` | Document-specific. |
| `proof` | `DataIntegrityProof`, cryptosuite `eddsa-jcs-2022`, `proofPurpose` `assertionMethod`, `verificationMethod` a method of the Hub DID document. |

**Version record** — `GET /v1/namespaces/{ns}/versions/{version}`. `credentialSubject`: `id`, `namespace`, `version`, `manifest` (`ni:`), `class`, `published_at`, `new_content_from`, `enforced_from`, `revoked_from` (instant or null). When a version is revoked the record is re-issued with the same `manifest` and the new `revoked_from`. A record has the same values, field by field, as its entry in the last listing that contains it.

**Version listing** — `GET /v1/namespaces/{ns}/versions`. `credentialSubject`: `id`, `namespace`, `sequence` (≥ 1, +1 on every issue of the namespace), `versions[]` (records ordered from lowest to highest).

**Listing membership.** A version is in `versions[]` while its reference state is `Scheduled`, `Published` or `Deprecated`, and additionally until `ends(W) + lease_margin + clock_skew` after it leaves that state (so that a client synchronising inside the lease still receives it). A version with non-null `revoked_from` is always in `versions[]`. The listing carries no states; whoever needs them computes them.

**Listing issue.** The Hub issues a listing on every date change of the namespace and at intervals of at most `freshness.ttl / 2`.

### Package and Manifest

A package is the set of files of a version. Its manifest is a `PackageManifest` credential whose `credentialSubject` has:

| Field | Card. | Rule |
| --- | --- | --- |
| `id` | 1 | `{namespace}/versions/{version}/manifest` |
| `namespace` | 1 | Namespace IRI |
| `version` | 1 | Space version |
| `lifecycle` | 1 | Resolved lifecycle parameters of the version (defaults applied) |
| `slots[]` | 1 | One per binding of the `SpaceProfile`: `slot`, `obligation`, `applies_to[]` (sorted, unique gates) |
| `profiles[]` | 1 if the space has an `odrl` slot, else 0..1 | For each bound profile, its IRI and its versioned IRI `{id}/{profileVersion}` |
| `files[]` | 1 | `path`, `media_type`, `digest` (`ni:`), `role`, optional `slot`, `applies_to[]`, `url` |

File roles are `json-schema`, `shacl`, `context` and `other`. JSON-LD contexts (`application/ld+json`) MUST carry `url`: the URL by which messages reference that context. The JSON-LD context of an `OdrlProfile` is published with role `context`. The package always contains `sources/draft.yaml`, the exact draft that was compiled.

**Verification** of a package by a client: the manifest digest equals the listing's `manifest`; the manifest proof verifies; every file's SHA-256 equals its `digest`; the set of files equals `files[]` exactly; the manifest's `version` equals the listing entry.

### `/v1` API

Responses are compact JSON-LD with the context of this specification (`{hub}/pub/_vhub/v1/context.jsonld` in self-hosted mode), errors included (`application/problem+json` with `code`, and `path`/`line` on validation findings). Every effectful operation records an event with a strictly increasing id.

| Method and path | Who | Effect | Success | Errors |
| --- | --- | --- | --- | --- |
| `POST /v1/namespaces` | admin | Create namespace | 201 | `NS_SLUG_INVALID`, `NS_EXISTS` |
| `GET /v1/namespaces`, `GET /v1/namespaces/{ns}` | public | — | 200 | `API_NOT_FOUND` |
| `GET/POST /v1/namespaces/{ns}/stewards`, `DELETE …/stewards/{id}` | see authorisation | List, assign, remove | 200/201/204 | `STEWARD_EXISTS`, `API_NOT_FOUND` |
| `POST /v1/namespaces/{ns}/vocabularies` | steward | Create | 201 | `VOCAB_NAME_INVALID`, `VOCAB_EXISTS`, `VOCAB_UPSTREAM_FAILED` |
| `GET …/vocabularies`, `GET …/vocabularies/{name}` | steward | — | 200 | `API_NOT_FOUND` |
| `PUT …/vocabularies/{name}/content` | steward | New hosted revision | 200 | `VOCAB_KIND_MISMATCH`, `VOCAB_MEDIA_TYPE_MISMATCH`, `VOCAB_UNPARSEABLE`, `VOCAB_TOO_LARGE` |
| `POST …/vocabularies/{name}:refresh` | steward | New proxy revision | 200 | `VOCAB_KIND_MISMATCH`, `VOCAB_UPSTREAM_FAILED`, … |
| `POST …/drafts` | steward | Create; `syntax`–`resolution` | 201, `ETag`, `Location` | compiler codes, Hub-context codes |
| `GET …/drafts/{id}` | steward | — | 200, `ETag` | `API_NOT_FOUND` |
| `PUT …/drafts/{id}` | steward | Replace with `If-Match` | 200, `ETag` | `API_PRECONDITION_REQUIRED` (428), `API_PRECONDITION_FAILED` (412), compiler codes |
| `POST …/drafts/{id}:validate` | steward | All phases, no effects | 200 report | `API_NOT_FOUND` |
| `POST …/drafts/{id}:propose` | steward | Freeze candidate | 201 | compiler codes |
| `GET …/candidates/{id}`, `GET …/candidates/{id}/files/{path}` | steward | — | 200 | `API_NOT_FOUND` |
| `POST …/candidates/{id}:approve` | steward | Release; body `{grace_window?}` | 201 signed record | `API_INVALID_STATE`, `DATES_*`, `SIGNER_KEY_NOT_PUBLISHED`, `RELEASE_ABORTED` |
| `POST …/candidates/{id}:reject` | steward | Back to draft; body `{comment}` | 200 | `API_INVALID_STATE` |
| `GET …/versions`, `GET …/versions/{version}` | public | — | 200, `Cache-Control: no-cache` | `API_NOT_FOUND` |
| `POST …/versions/{version}:revoke` | steward | Revocation; body `{justification, revoked_from?}` | 200 updated record | `DATES_*` of revocation |
| `GET /v1/events`; `GET …/{ns}/events` | admin; steward | Paginated by `after` | 200 | — |

Event types: `namespace.created`, `steward.assigned`, `steward.removed`, `vocabulary.created`, `vocabulary.revised`, `draft.created`, `draft.updated`, `candidate.proposed`, `candidate.approved`, `candidate.rejected`, `release.published`, `release.aborted`, `version.revoked`, `listing.issued`. Each carries `id`, `ts`, `principal`, `subject` and, when scoped, `namespace`.

### `/pub` API

Public and unauthenticated. Integrity does not depend on who serves it: each package is verified by its digest and its manifest proof; freshness comes from the listing's `validUntil`, not from caches.

| Method and path | Response | Cache |
| --- | --- | --- |
| `GET /pub/{ns}` | 303 to the JSON-LD context of the `odrl` slot of the head (any other context if none, else the manifest) | `no-cache` |
| `GET /pub/{ns}/{version}/{path}` | File of a version | `immutable`, `ETag` = hex SHA-256 |
| `GET /pub/{ns}/profiles/odrl/{token}/{file}` | 303 to `/pub/{ns}/{head}/profiles/odrl/{token}/{pv}/{file}`, where the head is the version in force at the reference instant that contains the profile | `no-cache` |
| `GET /pub/{ns}/profiles/odrl/{token}/{pv}/{file}` | 303 to the highest published version whose package contains that profile version | `no-cache` |
| `GET /pub/packages/{digest}/manifest.json` | Signed manifest | `immutable` |
| `GET /pub/blobs/sha256/{hex}` | File by hash | `immutable` |
| `GET /pub/{ns}/vocab/{name}` and `…/r/{n}` | 303 to latest revision; revision bytes | `no-cache`; `immutable` |
| `GET /pub/_vhub/v1/context.jsonld`, `…/vocab.ttl` | Context and vocabulary of this specification | `immutable` |
| `GET /.well-known/did.json` | Hub DID document (`did:web`) | `no-cache` |

### Keys and DID Document

In production the Hub DID is `did:web` (`pre.did-web`); `did:key` is a Laboratory mode feature and cannot rotate. The Hub serves its DID document at `/.well-known/did.json`, generated from its active key and its retained rotated keys. Each key is a `verificationMethod` of type `Multikey` with an Ed25519 `publicKeyMultibase` (the pairing that `eddsa-jcs-2022` expects) listed in `assertionMethod`. The Hub:

- signs only with a key published in its DID document at that instant, and checks it before every release;
- on rotation, publishes the new key before signing with it;
- keeps a rotated key in `assertionMethod` while any version it signed can still appear in a listing or is retained by a registered agreement, so that clients onboarding later can verify old manifests; only a compromised key is removed earlier.

### Context and Vocabulary of the Specification

`/pub/_vhub/v1/context.jsonld` (normative file `spec/schemas/context.jsonld`) defines the terms of `/v1` responses and signed documents, including the validation report (`valid`, `class`, `findings`, `suggested_version`, `required_bump`, `bump_reasons`). The properties `iss` and `sub` of stewards are defined in a type-scoped context of `Steward`, so that documents combining the VC 2.0 context (which protects `iss` and `sub`) with this context expand without conflict.

### Hub Requirements

| ID | Requirement | Verification (`T-` same number) |
| --- | --- | --- |
| REQ-HUB-001 | The Hub MUST reject every draft that fails a compiler phase or a Hub-context check, with one problem per finding. | Negative corpus: expected code per document |
| REQ-HUB-002 | Candidates MUST be immutable; `:approve` and `:reject` only from `open`, else `API_INVALID_STATE`. | Propose, edit draft, compare; approve twice |
| REQ-HUB-003 | No release without the approval of a steward of the namespace. | Approve as a steward of another namespace |
| REQ-HUB-004 | Release steps MUST run in order; a failure in steps 1–3 leaves nothing visible. | Fault injection per step |
| REQ-HUB-005 | Dates MUST follow the [Dates](#dates) table, including `min_grace_window`. | One test per row |
| REQ-HUB-006 | Approval MUST fail on `date.monotonic` or `date.max-versions`. | Version pairs violating each |
| REQ-HUB-007 | Emitted dates MUST never change; only `revoked_from` is added, once. | Diff of consecutive listings |
| REQ-HUB-008 | Listings MUST be issued on every date change and at most every `ttl/2`; `sequence` +1; validity `ttl`. | Observation over 3·ttl |
| REQ-HUB-009 | `versions[]` MUST follow the membership rule, including the lease extension. | All state transitions; sync inside the lease |
| REQ-HUB-010 | Records, listings and manifests MUST carry an `eddsa-jcs-2022` proof with an `assertionMethod` verification method. | Independent verification |
| REQ-HUB-011 | Immutable routes MUST serve the same bytes with `ETag` = SHA-256. | Repeated download and hash |
| REQ-HUB-012 | Listing and records MUST be `Cache-Control: no-cache`. | Headers |
| REQ-HUB-013 | Releases, artefacts, revisions, blobs and events MUST never be modified or deleted. | Mutation attempts on storage |
| REQ-HUB-014 | Revocation MUST meet the `revoke.*` invariants and issue a listing. | One test per invariant |
| REQ-HUB-015 | The Hub MUST NOT sign with a key absent from `assertionMethod` and MUST check its own DID document before releasing. | Release with unpublished key → `SIGNER_KEY_NOT_PUBLISHED` |
| REQ-HUB-016 | `GET /pub/{ns}` MUST answer 303 to the `odrl` profile context of the head (fallback: another context, then the manifest). | One request per case |
| REQ-HUB-017 | Non-public operations MUST require a valid token and follow the authorisation table. | Endpoint × role matrix |
| REQ-HUB-018 | `PUT` of a draft MUST require `If-Match` (428) and check it (412). | Concurrent writes |
| REQ-HUB-019 | Missing `/v1` resources MUST be `API_NOT_FOUND`. | Unknown id per endpoint |
| REQ-HUB-020 | Every effectful operation MUST emit an event with strictly increasing id. | Operations and events |
| REQ-HUB-021 | A record MUST equal its entry in the last listing that contains it. | Compare both |
| REQ-HUB-022 | Token validation MUST follow `token.*` in order. | One token per failing check |
| REQ-HUB-023 | Steward membership MUST be evaluated on every request. | Remove a steward between two calls |
| REQ-HUB-024 | Namespaces MUST be isolated and have their own sequence. | Two namespaces in parallel |
| REQ-HUB-025 | Slugs MUST match the pattern, be unique and immutable; `_vhub`, `packages` and `blobs` are reserved. | Invalid, duplicate and reserved slugs |
| REQ-HUB-026 | Vocabularies MUST follow the fields, content, size, revision and dereferencing rules. | Per rule |
| REQ-HUB-027 | Upstreams MUST be fetched only on create and refresh, never by `/pub`. | Count upstream calls |
| REQ-HUB-028 | Identical bytes MUST NOT create a new revision. | Upload twice |
| REQ-HUB-029 | `/v1` responses MUST be compact JSON-LD, errors included. | Expansion with the context |
| REQ-HUB-030 | `/pub/_vhub/v1` MUST serve the normative context byte for byte and the vocabulary. | Byte comparison |
| REQ-HUB-031 | Signed documents MUST have the common form of [Signed Documents](#signed-documents). | Schema validation |
| REQ-HUB-032 | With `did:web`, the Hub MUST serve its DID document at `/.well-known/did.json` with every published key under `assertionMethod`, and MUST publish a new key before signing with it. | Rotation during the test |
| REQ-HUB-033 | A rotated key MUST stay in `assertionMethod` while any version it signed can appear in a listing or is retained. | Onboard a client after rotation |
| REQ-HUB-034 | The profile routes of `/pub` MUST answer 303 as specified, and the `hub.space-base-url` and `hub.profile-base-url` checks MUST apply. | Each route; drafts with wrong base URLs |
| REQ-HUB-035 | `:validate` MUST return the validation report, with bump suggestion fields when the version is too low. | Stale draft after a release |
| REQ-HUB-036 | The manifest MUST carry `slots[]`, and `profiles[]` when the space has an `odrl` slot, and the `odrl` profile context with role `context`. | Manifest validation |

---

## Edge Client

### Contract

| | |
| --- | --- |
| Inputs | Configuration; rule set; version listing and packages; HTTP messages on its listeners; local clock |
| Outputs | Forwarded or rejected messages (`proxy`) or authorisation answers (`validator`); `VHub-Verdict`; events; status; agreement registry |
| Guarantee | REQ-SYS-001 |
| Not done | Evaluating an agreement's policy; modifying bodies; querying the Hub to decide |

### Modes

| Mode | Behaviour |
| --- | --- |
| `proxy` | The client is a reverse proxy (`dsp-ingress`, `mgmt-ingress`) or forward proxy (`dsp-egress`) in front of the connector and forwards accepted messages unchanged. |
| `validator` | The client is an HTTP authorisation service called by an existing proxy (Envoy `ext_authz` contract). It answers 200 to allow (with `VHub-Verdict` on `forward-notice`) and the rejection of [Responses](#responses) otherwise. Rules still match on listener: each proxy listener asks the client listener of the same name. |

Classification, actions, codes and events are identical in both modes.

### Listeners

| Listener | Intercepts | Needed for |
| --- | --- | --- |
| `dsp-ingress` | Incoming DSP messages and their responses | always (`pre.ingress`) |
| `mgmt-ingress` | Policy and offer creation through the management API | management validation |
| `dsp-egress` | Outgoing DSP messages | provider-side agreement registration (`pre.egress`) |
| `admin` | Administration API | always |

Authentication headers of requests are forwarded unchanged.

### Configuration

A JSON or YAML document (YAML restricted to the JSON model, no anchors or aliases) that validates against `spec/schemas/config.schema.json`.

| Field | Default | Rule |
| --- | --- | --- |
| `mode` | `proxy` | `proxy` or `validator` |
| `shacl` | `enforce` | `enforce`, `warn` or `off`: operator rollout of SHACL execution (`warn` reports violations as warnings, `off` skips shapes). Only `enforce` conforms |
| `trust.hub` | — | HTTPS base of the Hub |
| `trust.namespace` | — | Namespace slug |
| `trust.hub_did` | — | `did:web:…` (or `did:key:…` in Laboratory mode) |
| `trust.context` | `https://w3id.org/alexandria-vhub/v1` | Context IRI expected in signed documents |
| `trust.did_ttl` | `PT6H` | Maximum age of the cached DID document |
| `upstreams.dsp`, `upstreams.management` | — | Connector endpoints (`proxy` mode) |
| `listeners.<name>.bind` | — | `host:port`; `admin` required |
| `rules.seed` | — | `file:` URI of the initial rule set, read only when the rule store is empty |
| `default_action` | `forward` | For messages matching no rule |
| `unknown_agreement` | `forward` | See [Agreements](#agreements) |
| `audit.window` | `100` | Catalog responses kept for passive audit |
| `retention.gc_interval` | `P1D` | Package collection interval |
| `events.sink` | — | `file:`, `http:` or `https:` |

| Invariant | Rule | Code |
| --- | --- | --- |
| `config.schema` | The document validates against the schema. | `CONFIG_SCHEMA` |
| `config.seed-readable` | With an empty rule store, `rules.seed` is readable. | `CONFIG_RULES_SEED_UNREADABLE` |

### Rule Set

The rule set is a versioned document (`revision`, `rules[]`) that validates against `spec/schemas/rules.schema.json`. It is managed through the administration API with `If-Match` on the revision, persisted across restarts, and seeded only when the store is empty. Each rule has `id`, optional `description`, `priority`, `listener`, `match` (`method`, `path` template with `{name}` segments, optional `body[]` conditions on JSON Pointers: `exists`, `equals`, `one_of`), `message` (DSP type or `management`), `verify` (`gates[]`, optional `select` JSON Pointer of the node to validate, default the whole body), `mode` (default `observe`) and optional `validate_response` (`gate: catalog_entry`, `mode` `observe` or `shadow`).

| Invariant | Rule | Code |
| --- | --- | --- |
| `rule.schema` | Every rule validates against the schema. | `RULES_SCHEMA` |
| `rule.unique-id` | Rule ids are unique. | `RULES_DUPLICATE_ID` |
| `rule.unique-priority` | Priorities are unique per listener. | `RULES_DUPLICATE_PRIORITY` |
| `rule.gate-message` | `agreement_admission` only with `TransferRequestMessage`; `validate_response` only with `CatalogRequestMessage` or `DatasetRequestMessage`. | `RULES_GATE_MESSAGE_MISMATCH` |
| `rule.upstream` | A rule on `mgmt-ingress` requires `upstreams.management`. | `RULES_UPSTREAM_MISSING` |

A change is validated against the whole resulting set; a rejected change leaves the current set untouched. Each message is decided with a single rule revision; changes emit `vhub.rules`.

**Rule selection** (`select_rule`). Candidates are the rules with the message's listener, method and a matching path, ordered by ascending priority. If the body is not JSON, the first candidate is selected and the classification is `MESSAGE_UNPARSEABLE`. Otherwise the first candidate whose body conditions all hold is selected. If none, `default_action` applies (`RULE_DEFAULT_REJECT` when it is `reject`).

The default rule set for DSP 2025-1 is in [Default DSP Rule Set](#default-dsp-rule-set).

### Synchronisation and Verification

The client obtains `GET {hub}/v1/namespaces/{ns}/versions` (public) and verifies the packages of the versions listed. A failure leaves the document unaccepted, keeps the last valid state and emits `vhub.sync` with the code. Checks run in this order:

| Invariant | Check | Code |
| --- | --- | --- |
| `sync.fetch` | The listing is obtained; a 404 means the namespace does not exist. | `SYNC_UNREACHABLE`, `SYNC_NAMESPACE_NOT_FOUND` |
| `sync.shape` | Schema, `@context`, `issuer` = `trust.hub_did`, namespace = configured. | `SYNC_MALFORMED` |
| `sync.proof` | The proof verifies ([Proof Verification](#proof-verification)). | `SYNC_SIGNATURE_INVALID`, `SYNC_DID_UNRESOLVABLE` |
| `sync.fresh` | `validUntil` is after the local instant. | `SYNC_EXPIRED` |
| `sync.sequence` | `sequence` ≥ the last accepted; if equal, identical bytes. | `SYNC_ROLLBACK`, `SYNC_SEQUENCE_CONFLICT` |
| `sync.revocations-kept` | Every version revoked in the last accepted listing is still present with the same `revoked_from`. | `SYNC_REVOCATION_DROPPED` |
| `sync.dates-stable` | No date of a known version changed, except adding `revoked_from`. | `SYNC_DATES_CHANGED` |
| `package.digest` | For each unverified version, the manifest digest equals `manifest`. | `SYNC_MANIFEST_DIGEST_MISMATCH` |
| `package.proof` | The manifest proof verifies. | `SYNC_MANIFEST_SIGNATURE_INVALID`, `SYNC_DID_UNRESOLVABLE` |
| `package.file-hash` | Each file matches its digest. | `SYNC_FILE_HASH_MISMATCH` |
| `package.file-set` | The file set equals `files[]` exactly. | `SYNC_FILE_SET_MISMATCH` |
| `package.coherent` | The manifest `version` equals the listing entry. | `SYNC_INCOHERENT` |
| `sync.dates-valid` | For each version, with the lifecycle of its own manifest: `new_content_from − published_at ≥ propagation_window` (except `initial`); `enforced_from ≥ new_content_from`; `initial` has `enforced_from = new_content_from`; a `breaking` version has `enforced_from − new_content_from ≥ min_grace_window`; among non-revoked versions `enforced_from` does not decrease. | `SYNC_DATES_INVALID` |

If any version fails a `package.*` or `sync.dates-valid` check, the whole listing is discarded: a partial listing would give each client a different V_t. A package is used whole or not at all.

### Proof Verification

The client caches the Hub DID document and the instant of its last resolution `resolved_at`. Resolving means obtaining the DID document (`did:web`) and replacing the cache with the result.

| Invariant | Rule |
| --- | --- |
| `proof.options` | The proof uses `eddsa-jcs-2022`, `proofPurpose` `assertionMethod` and a verification method of the Hub DID; otherwise it is invalid. |
| `proof.cache` | Without cache, or with `t_l − resolved_at ≥ did_ttl`, resolve. If resolution fails and a cache exists, keep it and emit `DID_REFRESH_FAILED`; without cache the proof cannot be verified: `SYNC_DID_UNRESOLVABLE`. |
| `proof.lookup` | If the verification method is in `assertionMethod` of the cache and the proof verifies, it is valid. |
| `proof.refresh` | If not, and `t_l − resolved_at ≥ PT1M`, resolve again and repeat the lookup; if it now verifies with a method absent from the previous cache, emit `DID_KEY_ROTATED`. |
| `proof.reject` | Otherwise the proof is invalid. |

The latest resolution always replaces the cache. An accepted document is never re-verified; a later rotation does not invalidate what was accepted (informative).

### State Machine

State is a function of the last accepted listing and the local instant. Events: **verified** — a listing is accepted and all packages of its `versions[]` are verified; **expired** — `t_l ≥ validUntil` of the last accepted listing; **stale** — `t_l − validUntil ≥ max_staleness`.

| State | verified | expired | stale |
| --- | --- | --- | --- |
| `Onboarding` | `Active` if \|V_t\| ≤ 1, `Transition` if ≥ 2 | stays | stays |
| `Active` | `Active` or `Transition` | `Degraded` | — |
| `Transition` | `Active` or `Transition` | `Degraded` | — |
| `Degraded` | `Active` or `Transition` | stays | `FailClosed` |
| `FailClosed` | `Active` or `Transition` | stays | stays |

`Active` and `Transition` switch whenever \|V_t\| changes. Every transition emits `vhub.state`.

| State | Classification |
| --- | --- |
| `Onboarding` | `violation` `CLIENT_NOT_READY` |
| `Active`, `Transition` | [Classification](#classification) |
| `Degraded` | `degraded.<gate>` = `continue`: classification with the last accepted listing; `reject`: `violation` `CLIENT_DEGRADED_REJECT` |
| `FailClosed` | `violation` `CLIENT_FAIL_CLOSED` |

### Set in Force

The client evaluates the version states on its local instant t_l, moving each boundary L towards tolerance. A version V of the last accepted listing is in force locally iff `new_content_from(V) − L ≤ t_l`, not `revoked_from(V) + L ≤ t_l`, and `t_l < ends(W) + L` for every W > V in `versions[]`. V_t is ordered from highest to lowest; the head is the first.

### Classification

**Evaluation against one version** — `evaluate(m, g, v)`:

1. The node to validate is the one selected by `verify.select` (whole body by default). If it is not JSON, the whole classification is `violation` `MESSAGE_UNPARSEABLE`.
2. The slots considered are those of the manifest of v whose obligation is `mandatory` or `recommended` and whose `applies_to` contains g; `optional` slots are not evaluated.
3. For each slot, the artefacts of the package with that `slot` and with g in `applies_to` are applied:
   - `json-schema` validates the JSON (the whole envelope for `dsp_message`, the selected node otherwise); each error is a `Violation` finding.
   - `shacl` validates the RDF graph obtained by expanding the whole message as JSON-LD. Expansion uses a document loader that resolves only URLs listed as `url` in the manifest of v; any other `@context` is a `Violation` with `CONTEXT_NOT_IN_PACKAGE`. The data graph is the expanded message only. Results keep their SHACL severity (`sh:Violation`, `sh:Warning`, `sh:Info`). The client MUST support SHACL Core completely; SHACL-SPARQL, SHACL-AF and SHACL-JS are not required (the compiler never emits them).
   - `context` and `other` are not applied.
4. `pass(m, g, v)` is true iff no `mandatory` slot has a `Violation` finding.

The operator MAY run SHACL in a gradual mode (`off`, `warn`, `enforce`) while rolling out; a conforming client runs it in `enforce`.

**Normative pseudocode**

```
classify(m, g, t_l):
  if state == Onboarding:                         return violation(CLIENT_NOT_READY)
  if state == FailClosed:                         return violation(CLIENT_FAIL_CLOSED)
  if state == Degraded and degraded[g] == reject: return violation(CLIENT_DEGRADED_REJECT)
  Vt := in_force(t_l)                             # highest first
  if Vt is empty:                                 return violation(NO_VERSION_IN_FORCE)
  h := Vt[0]
  r := evaluate(m, g, h)
  if r.pass:
     return ok(info = r.recommended_violations → VERDICT_RECOMMENDED_NONCONFORMANT,
               r.shacl_warnings              → VERDICT_SHACL_WARNING)
  for v in Vt[1:]:
     if evaluate(m, g, v).pass:
        return warning(VERDICT_NOT_IN_HEAD, version = v, sunset = end(v))
  return violation(VERDICT_VIOLATION, findings = r.findings)
```

`end(v)` is the lowest `ends(W)` among W > v, in reference time without L; if it is ∞ the classification carries no `sunset`.

**Actions**

| Mode | `ok` | `warning` | `violation` |
| --- | --- | --- | --- |
| `observe` | not evaluated: `forward`, no event | same | same |
| `shadow` | `forward`; events for info findings | `forward`; event | `forward`; event |
| `enforce` | `forward`; events for info findings | `forward-notice`; event | `reject`; event |

The rule's action is the most restrictive among its gates in `enforce` (`reject` > `forward-notice` > `forward`); with no gate in `enforce` it is `forward`. Each gate produces its own event.

### Responses

| Action | DSP route | Management route | `validator` mode |
| --- | --- | --- | --- |
| `forward` | Connector response unchanged | same | 200 |
| `forward-notice` | Connector response plus `VHub-Verdict` | same | 200 with `VHub-Verdict` |
| `reject` | 400 with the DSP error body of the message type (`code`, `reason` with one finding per element) and `VHub-Verdict` | 422 `application/problem+json` with `code`, `findings` and `VHub-Verdict` | the same rejection |

| Message type | DSP error |
| --- | --- |
| `CatalogRequestMessage`, `DatasetRequestMessage` | `CatalogError` |
| `Contract*Message`, `ContractNegotiation*Message` | `ContractNegotiationError` |
| `Transfer*Message` | `TransferError` |

`providerPid` and `consumerPid` are copied from the incoming message; when the incoming message has none, the field is `null`.

**`VHub-Verdict`** is an RFC 9651 List with one Item per gate in `enforce` whose classification is not `ok`. Each Item is a Token (`warning` or `violation`) with parameters `gate` (Token), `code` (String), `version` (String, `warning` only) and `sunset` (Date, `warning` only, when finite). Example: `VHub-Verdict: warning;gate=policy_intake;code="VERDICT_NOT_IN_HEAD";version="1.0.0";sunset=@1793613600`.

### Agreements

**Capture.** A rule whose `message` is `ContractAgreementMessage` captures the agreement when the final action is not `reject` and the destination answers 2xx, before the response is returned. On `dsp-egress` the entry has `role: provider`; on `dsp-ingress`, `role: consumer`. The registered version is the one that passed: the head if the classification was `ok`, the indicated version if `warning`. If every gate was `observe` or `shadow` and none passed, the head is registered with `source: unverified`.

| Field | Rule |
| --- | --- |
| `agreement_id` | `@id` of the Agreement; unique key |
| `provider_pid`, `consumer_pid` | From the message |
| `role` | `provider` or `consumer` |
| `version`, `manifest` | See above |
| `declared_profile` | `odrl:profile` of the Agreement, or null |
| `recorded_at` | Local instant |
| `source` | `dsp-egress`, `dsp-ingress` or `unverified` |

If `declared_profile` is not one of the `profiles[]` of the manifest of `version`, the client emits `AGREEMENT_PROFILE_MISMATCH`; the entry does not change. Entries are kept indefinitely in this version.

**Admission** of a `TransferRequestMessage` by gate `agreement_admission`:

| Registry | Condition | Classification | Code |
| --- | --- | --- | --- |
| exists | not `revoked_from(version) + L ≤ t_l` | `ok` | — |
| exists | `revoked_from(version) + L ≤ t_l` | `violation` | `AGREEMENT_VERSION_REVOKED` |
| absent | `unknown_agreement = forward` | `ok` with event | `AGREEMENT_UNKNOWN` (info) |
| absent | `unknown_agreement = reject` | `violation` | `AGREEMENT_UNKNOWN` |

On accepting a listing with a new revocation the client emits one `AGREEMENT_REVOCATION_SCHEDULED` per registered agreement of that version.

### Passive Audit

The client keeps the last `audit.window` responses observed on rules with `validate_response`. When it verifies a new version X it classifies each of them with gate `catalog_entry` at `new_content_from(X)` and `enforced_from(X)` and emits `AUDIT_WILL_WARN` or `AUDIT_WILL_REJECT` for each that would give `warning` or `violation`; the report is at `GET /audit/reports/latest`. The audit never sends requests to the connector.

### Package Collection

Every `retention.gc_interval` the client deletes the packages of versions that are no longer in `versions[]` and are not referenced by a registered agreement.

### Administration API

Served only on the `admin` listener; authentication is chosen by the operator (mTLS or bearer). Errors are `application/problem+json`.

| Method and path | Response |
| --- | --- |
| `GET /status` | `namespace`, `state`, `versions[]` (`version`, `manifest`, `local_role` ∈ `head`, `in_force`, `scheduled`, `retained`), `last_accepted_listing` (`sequence`, `validFrom`, `validUntil`), `hub_did` (`did`, `resolved_at`), `clock_skew_estimate_ms`, `gates` |
| `GET /versions` | Known versions with dates, reference state and retention |
| `POST /sync` | Synchronise now |
| `GET /rules`, `GET /rules/{id}` | Rule set (`ETag` = revision), one rule |
| `PUT /rules`, `POST /rules`, `PUT /rules/{id}`, `DELETE /rules/{id}` | Changes with `If-Match` (`API_PRECONDITION_REQUIRED`, `API_PRECONDITION_FAILED`, `RULES_*`) |
| `POST /rules:explain` | Decides a sample request like the hot path, without effects or events |
| `GET /agreements/{id}` | Entry and whether it is usable now; `API_NOT_FOUND` |
| `GET /audit/reports/latest` | Passive audit report |
| `GET /healthz`, `GET /readyz` | Process up; ready in `Active`, `Transition`, `Degraded` (503 in `Onboarding`, `FailClosed`) |
| `GET /metrics` | OpenMetrics: classifications per gate, version and result; listing age; latency |

If `clock_skew_estimate_ms` (from the Hub `Date` header) exceeds `clock_skew`, the client emits `CLOCK_SKEW_EXCEEDED`; the estimate never changes a decision.

**Events:** `vhub.verdict` (one per evaluated gate whose classification is not `ok`, and per info finding; schema `verdict-event.schema.json`), `vhub.sync`, `vhub.state`, `vhub.agreement`, `vhub.audit`, `vhub.rules`.

### Edge Client Requirements

| ID | Requirement | Verification (`T-` same number) |
| --- | --- | --- |
| REQ-CLI-001 | At start the client MUST check `config.schema` and `config.seed-readable` and exit non-zero with the code if one fails. | One negative file per invariant |
| REQ-CLI-002 | Until the first verification the client MUST classify as `Onboarding`. | Traffic before first sync |
| REQ-CLI-003 | The client MUST synchronise at start and at most every `sync_interval` of the head package. | Interval measurement |
| REQ-CLI-004 | The client MUST apply the `sync.*` checks to every listing. | One negative document per check |
| REQ-CLI-005 | Last sequence, known dates and DID cache MUST survive restarts. | Restart with rollback |
| REQ-CLI-006 | A version failing `package.*` or `sync.dates-valid` MUST discard the whole listing. | Corrupt version in a two-version listing |
| REQ-CLI-007 | A package MUST be used whole or not at all. | Fault mid-download |
| REQ-CLI-008 | The client MUST follow the state machine. | One test per cell |
| REQ-CLI-009 | V_t MUST be computed with the lease margin. | ±1 s around each boundary |
| REQ-CLI-010 | JSON-LD expansion MUST resolve only manifest URLs. | Remote `@context` → `CONTEXT_NOT_IN_PACKAGE`, no traffic |
| REQ-CLI-011 | Classification MUST follow the pseudocode. | Corpus (message, instant) → classification |
| REQ-CLI-012 | Actions MUST follow the mode and combination tables. | Mode × classification × gates |
| REQ-CLI-013 | Responses MUST follow [Responses](#responses) in both modes. | Per action, route and type |
| REQ-CLI-014 | Bodies and headers of forwarded requests and response bodies MUST be unchanged; only `VHub-Verdict` is added. | Byte comparison |
| REQ-CLI-015 | Agreement capture MUST follow its rules and happen before answering. | 2xx and non-2xx destination |
| REQ-CLI-016 | Admission MUST follow its table; revocations MUST emit `AGREEMENT_REVOCATION_SCHEDULED`. | Per row; two affected agreements |
| REQ-CLI-017 | Packages of agreement versions MUST be kept. | Retired version with agreement → `retained` |
| REQ-CLI-018 | `Degraded` and `FailClosed` classification MUST follow the state table. | Unreachable Hub for ttl and ttl + max_staleness |
| REQ-CLI-019 | The administration API MUST NOT be served on DSP or management listeners. | `/status` through `dsp-ingress` reaches the connector |
| REQ-CLI-020 | `GET /status` MUST return its fields. | Validation |
| REQ-CLI-021 | The client MUST emit the events; each `vhub.verdict` MUST validate against its schema. | Corpus and validation |
| REQ-CLI-022 | A message matching no rule MUST get `default_action`. | Each value |
| REQ-CLI-023 | Passive audit MUST follow its rules. | Observed catalog and invalidating version |
| REQ-CLI-024 | Proof verification MUST follow `proof.*`; an accepted document MUST NOT be re-verified. | Rotation; tampered byte; removed key |
| REQ-CLI-025 | The client MUST emit `CLOCK_SKEW_EXCEEDED` above `clock_skew`. | Shifted clock |
| REQ-CLI-026 | Unknown agreement or rule ids MUST be `API_NOT_FOUND`. | Negative request per endpoint |
| REQ-CLI-027 | The client MUST resolve `did:web` at `did_ttl` and at most once a minute because of failing proofs. | Accelerated clock; one hundred bad proofs |
| REQ-CLI-028 | Rule changes MUST require `If-Match` and the `rule.*` invariants on the whole set. | Per invariant |
| REQ-CLI-029 | Each message MUST be decided with one rule revision; changes emit `vhub.rules`. | Concurrent change |
| REQ-CLI-030 | Rule selection MUST follow `select_rule`. | Priority and body conditions |
| REQ-CLI-031 | The rule set MUST survive restarts; the seed is used only with an empty store. | Restart |
| REQ-CLI-032 | `:explain` MUST decide like the hot path without effects. | Compare decisions and events |
| REQ-CLI-033 | Package collection MUST follow its rule. | Collection with and without agreements |
| REQ-CLI-034 | `sync.shape` failures MUST be `SYNC_MALFORMED`. | Wrong issuer, context, namespace, shape |
| REQ-CLI-035 | The client MUST execute `shacl` artefacts with full SHACL Core over the expanded message and keep result severities. | Corpus with Violation and Warning shapes |
| REQ-CLI-036 | `proxy` and `validator` modes MUST produce the same classification, action, codes and events. | Same corpus in both modes |

---

## Documents

| ID | Requirement | Schema |
| --- | --- | --- |
| REQ-DOC-001 | The version listing MUST validate. | `versions.schema.json` |
| REQ-DOC-002 | The version record MUST validate. | `version.schema.json` |
| REQ-DOC-003 | The client configuration MUST validate. | `config.schema.json` |
| REQ-DOC-004 | `vhub.verdict` events MUST validate. | `verdict-event.schema.json` |
| REQ-DOC-005 | The rule set MUST validate. | `rules.schema.json` |
| REQ-DOC-006 | The manifest MUST validate, including `slots[]`. | `manifest.schema.json` |

---

## Codes

### Severities and Channels

| Severity | Meaning |
| --- | --- |
| `error` | The operation is rejected, the document is not accepted or the process does not start. |
| `warning` | The message is forwarded with `VHub-Verdict` (`forward-notice`). |
| `info` | Only an event; the action does not change. |

| Channel | Where the code appears |
| --- | --- |
| `problem` | `code` of a problem+json (`/v1`, management route, administration API) |
| `startup` | Exit message of the client when it refuses to start |
| `sync` | `vhub.sync` event |
| `classification` | `vhub.verdict` event and, on `reject` or `forward-notice`, the response |
| `event` | `vhub.agreement`, `vhub.audit` or `vhub.state` event |

### Hub Catalog

The catalog is closed; the machine-readable form with the negative case of each code is `spec/catalogs/hub-codes.tsv`. Compiler codes (including `LIFECYCLE_*`) belong to the *Profile Language* catalog; the Hub returns them as problems (REQ-HUB-001).

| Code | Emitter | Channel | Severity | Requirement |
| --- | --- | --- | --- | --- |
| `API_UNAUTHENTICATED` | Hub | problem | error | REQ-HUB-017, 022 |
| `API_FORBIDDEN_ROLE` | Hub | problem | error | REQ-HUB-003, 017, 023 |
| `API_PRECONDITION_REQUIRED` | Hub, Edge Client | problem | error | REQ-HUB-018, REQ-CLI-028 |
| `API_PRECONDITION_FAILED` | Hub, Edge Client | problem | error | REQ-HUB-018, REQ-CLI-028 |
| `API_NOT_FOUND` | Hub, Edge Client | problem | error | REQ-HUB-019, REQ-CLI-026 |
| `API_INVALID_STATE` | Hub | problem | error | REQ-HUB-002 |
| `NS_SLUG_INVALID` | Hub | problem | error | REQ-HUB-025 |
| `NS_EXISTS` | Hub | problem | error | REQ-HUB-025 |
| `STEWARD_EXISTS` | Hub | problem | error | REQ-HUB-023 |
| `VOCAB_NAME_INVALID` | Hub | problem | error | REQ-HUB-026 |
| `VOCAB_EXISTS` | Hub | problem | error | REQ-HUB-026 |
| `VOCAB_KIND_MISMATCH` | Hub | problem | error | REQ-HUB-026 |
| `VOCAB_MEDIA_TYPE_MISMATCH` | Hub | problem | error | REQ-HUB-026, 027 |
| `VOCAB_UNPARSEABLE` | Hub | problem | error | REQ-HUB-026 |
| `VOCAB_TOO_LARGE` | Hub | problem | error | REQ-HUB-026 |
| `VOCAB_UPSTREAM_FAILED` | Hub | problem | error | REQ-HUB-027 |
| `BUNDLE_WITHOUT_SPACE` | Hub | problem | error | REQ-HUB-001 |
| `SPACE_BASE_URL_MISMATCH` | Hub | problem | error | REQ-HUB-034 |
| `PROFILE_BASE_URL_MISMATCH` | Hub | problem | error | REQ-HUB-034 |
| `RELEASE_ABORTED` | Hub | problem | error | REQ-HUB-004 |
| `SIGNER_KEY_NOT_PUBLISHED` | Hub | problem | error | REQ-HUB-004, 015 |
| `DATES_GRACE_ON_COMPATIBLE` | Hub | problem | error | REQ-HUB-005 |
| `DATES_GRACE_TOO_SHORT` | Hub | problem | error | REQ-HUB-005 |
| `DATES_JUSTIFICATION_REQUIRED` | Hub | problem | error | REQ-HUB-014 |
| `DATES_NON_MONOTONIC` | Hub | problem | error | REQ-HUB-006 |
| `DATES_TOO_MANY_VERSIONS` | Hub | problem | error | REQ-HUB-006 |
| `DATES_REVOCATION_TOO_EARLY` | Hub | problem | error | REQ-HUB-014 |
| `DATES_REVOKE_LEAVES_NO_HEAD` | Hub | problem | error | REQ-HUB-014 |
| `DATES_ALREADY_REVOKED` | Hub | problem | error | REQ-HUB-014 |
| `CONFIG_SCHEMA` | Edge Client | startup | error | REQ-CLI-001 |
| `CONFIG_RULES_SEED_UNREADABLE` | Edge Client | startup | error | REQ-CLI-001 |
| `RULES_SCHEMA` | Edge Client | problem, startup | error | REQ-CLI-028 |
| `RULES_DUPLICATE_ID` | Edge Client | problem, startup | error | REQ-CLI-028 |
| `RULES_DUPLICATE_PRIORITY` | Edge Client | problem, startup | error | REQ-CLI-028 |
| `RULES_GATE_MESSAGE_MISMATCH` | Edge Client | problem, startup | error | REQ-CLI-028 |
| `RULES_UPSTREAM_MISSING` | Edge Client | problem, startup | error | REQ-CLI-028 |
| `SYNC_UNREACHABLE` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_NAMESPACE_NOT_FOUND` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_MALFORMED` | Edge Client | sync | error | REQ-CLI-004, 034 |
| `SYNC_SIGNATURE_INVALID` | Edge Client | sync | error | REQ-CLI-004, 024 |
| `SYNC_DID_UNRESOLVABLE` | Edge Client | sync | error | REQ-CLI-027 |
| `DID_KEY_ROTATED` | Edge Client | sync | info | REQ-CLI-024 |
| `DID_REFRESH_FAILED` | Edge Client | sync | info | REQ-CLI-027 |
| `SYNC_EXPIRED` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_ROLLBACK` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_SEQUENCE_CONFLICT` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_REVOCATION_DROPPED` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_DATES_CHANGED` | Edge Client | sync | error | REQ-CLI-004 |
| `SYNC_DATES_INVALID` | Edge Client | sync | error | REQ-CLI-004, 006 |
| `SYNC_MANIFEST_DIGEST_MISMATCH` | Edge Client | sync | error | REQ-CLI-006 |
| `SYNC_MANIFEST_SIGNATURE_INVALID` | Edge Client | sync | error | REQ-CLI-006, 024 |
| `SYNC_FILE_HASH_MISMATCH` | Edge Client | sync | error | REQ-CLI-007 |
| `SYNC_FILE_SET_MISMATCH` | Edge Client | sync | error | REQ-CLI-007 |
| `SYNC_INCOHERENT` | Edge Client | sync | error | REQ-CLI-007 |
| `CLIENT_NOT_READY` | Edge Client | classification | error | REQ-CLI-002 |
| `CLIENT_DEGRADED_REJECT` | Edge Client | classification | error | REQ-CLI-018 |
| `CLIENT_FAIL_CLOSED` | Edge Client | classification | error | REQ-CLI-018 |
| `NO_VERSION_IN_FORCE` | Edge Client | classification | error | REQ-CLI-011 |
| `MESSAGE_UNPARSEABLE` | Edge Client | classification | error | REQ-CLI-011, 030 |
| `CONTEXT_NOT_IN_PACKAGE` | Edge Client | classification | error | REQ-CLI-010 |
| `VERDICT_VIOLATION` | Edge Client | classification | error | REQ-CLI-011 |
| `VERDICT_NOT_IN_HEAD` | Edge Client | classification | warning | REQ-CLI-011 |
| `VERDICT_RECOMMENDED_NONCONFORMANT` | Edge Client | classification | info | REQ-CLI-011 |
| `VERDICT_SHACL_WARNING` | Edge Client | classification | info | REQ-CLI-011, 035 |
| `RULE_DEFAULT_REJECT` | Edge Client | classification | error | REQ-CLI-022 |
| `AGREEMENT_VERSION_REVOKED` | Edge Client | classification | error | REQ-CLI-016 |
| `AGREEMENT_UNKNOWN` | Edge Client | classification | error (reject) / info (forward) | REQ-CLI-016 |
| `AGREEMENT_PROFILE_MISMATCH` | Edge Client | event | info | REQ-CLI-015 |
| `AGREEMENT_REVOCATION_SCHEDULED` | Edge Client | event | info | REQ-CLI-016 |
| `AUDIT_WILL_WARN` | Edge Client | event | info | REQ-CLI-023 |
| `AUDIT_WILL_REJECT` | Edge Client | event | info | REQ-CLI-023 |
| `CLOCK_SKEW_EXCEEDED` | Edge Client | event | info | REQ-CLI-025 |

### Traceability

Each requirement has a test with the same number and each code a negative case; `spec/requirements.tsv` and `spec/catalogs/*.tsv` are the machine-readable sources from which the traceability matrix is generated (`go run ./conformance/trace` in the reference implementation). The conformance suite is a language-neutral corpus — drafts, messages, instants, rule sets and expected outputs — executed by a runner; the Go runner of the reference implementation is one runner among possible others.

| Test | Compares | Criterion |
| --- | --- | --- |
| T-SYS-001 | Two Edge Clients, ideally of different implementations, on the same corpus | Classification, action and codes identical per pair; finding texts are not compared |
| T-HUB-010 | Proofs of listings and records | Two independent JCS serialisations give the same bytes |
| T-HUB-005 | Dates | Two implementations compute identical dates for every row |

---

## Worked Example (informative)

Parameters are the defaults. Client and reference clocks coincide.

| Version | Class | `published_at` | `new_content_from` | `enforced_from` | Change |
| --- | --- | --- | --- | --- | --- |
| 1.0.0 | `initial` | 2026-09-01T10:00:00Z | 2026-09-01T10:00:00Z | 2026-09-01T10:00:00Z | Allows `odrl:use` and `ex:access`, deprecated from the start in favour of `odrl:read` |
| 2.0.0 | `breaking` | 2026-10-01T10:00:00Z | 2026-10-03T10:00:00Z | 2026-11-02T10:00:00Z | Retires `ex:access` (a retirement needs an earlier release that deprecates the term), adds `odrl:read` |

Messages, all `ContractRequestMessage` on a rule with `[dsp_message, policy_intake]` in `enforce`: m1 uses `odrl:use` (both versions), m2 `ex:access` (1.0.0 only), m3 `odrl:read` (2.0.0 only).

| Local instant | V_t | m1 | m2 | m3 |
| --- | --- | --- | --- | --- |
| 2026-10-02T12:00:00Z | {1.0.0} | ok | ok | violation → reject |
| 2026-10-03T09:59:55Z | {2.0.0, 1.0.0} (expansion at `new_content_from − L` = 09:59:50) | ok | warning → forward-notice | ok |
| 2026-10-10T12:00:00Z | {2.0.0, 1.0.0} | ok | warning, `sunset=@1793613600` | ok |
| 2026-11-02T10:00:05Z | {2.0.0, 1.0.0} (contraction at `enforced_from + L` = 10:00:10) | ok | warning | ok |
| 2026-11-05T12:00:00Z | {2.0.0} | ok | violation → reject | ok |

The row at 10:00:05 holds for any client, including one that synchronises at 10:00:02: 1.0.0 is still in `versions[]` until 10:00:15 (`ends + lease_margin + clock_skew`).

Reference states of 1.0.0: `Published` until 2026-10-03T10:00:00Z, `Deprecated` until 2026-11-02T10:00:00Z, `Retired` afterwards.

**Agreement.** Agreement A1 is concluded on 2026-10-10 using `ex:access`; its classification is `warning`, so it is registered with 1.0.0. On 2026-11-05 a transfer of A1 is `ok` (retired versions keep agreements usable). On 2026-11-10T00:00:00Z a steward revokes 1.0.0 without a date: `revoked_from = R + P2D = 2026-11-12T00:00:00Z`; 1.0.0 reappears in the listing with `revoked_from` and the client emits `AGREEMENT_REVOCATION_SCHEDULED` for A1. A transfer at 00:00:05 is `ok`; at 00:00:10 it is `violation` → `TransferError` with `AGREEMENT_VERSION_REVOKED`.

**Approval invariants for 2.0.0:** `date.monotonic` (2026-11-02 ≥ 2026-09-01) and `date.max-versions` (2 versions in force on 2026-10-03; maximum 4).

---

## Open Questions

None blocks this version. Topics deliberately left for later are collected in `docs/internal/spec/future-work.md`: compromise of the Hub key and a root of trust above its DID document; deletion and expiry of registered agreements; vendored profiles per namespace.

---

## Normative Files

| File | Content |
| --- | --- |
| `spec/schemas/versions.schema.json` | Version listing |
| `spec/schemas/version.schema.json` | Version record |
| `spec/schemas/manifest.schema.json` | Package manifest |
| `spec/schemas/config.schema.json` | Edge Client configuration |
| `spec/schemas/rules.schema.json` | Rule set |
| `spec/schemas/verdict-event.schema.json` | `vhub.verdict` event |
| `spec/schemas/context.jsonld` | JSON-LD context of this specification |
| `spec/catalogs/hub-codes.tsv` | Hub catalog with negative cases |
| `deploy/server.schema.json` | Hub configuration of the reference implementation, including `signing.retained_keys` (informative) |
| `spec/requirements.tsv` | Requirements |

The examples in `spec/examples/` validate against these schemas.

---

## Default DSP Rule Set

Paths are relative to the DSP base (provider) or to the callback base (consumer). All rules start in `observe`; the operator moves each to `shadow` and then to `enforce`. `events` and `termination` use `{pid}` because provider and consumer routes have the same shape. `verify.select` points `policy_intake` at the policy the message carries: the offer of a request or offer message, the agreement of an agreement message; `dsp_message` always validates the whole envelope. The rule set in `spec/examples/rules.json` (and its copy `deploy/rules.seed.json`) is this table, except that `contract-request` is already in `enforce`, as the Worked Example assumes.

| Listener | Method and path | `message` | `verify.gates` | `verify.select` |
| --- | --- | --- | --- | --- |
| `dsp-ingress` | `POST /catalog/request` | `CatalogRequestMessage` | `dsp_message`; `validate_response: catalog_entry` | — |
| `dsp-ingress` | `GET /catalog/datasets/{id}` | `DatasetRequestMessage` | `dsp_message`; `validate_response: catalog_entry` | — |
| `dsp-ingress` | `POST /negotiations/request` | `ContractRequestMessage` | `dsp_message`, `policy_intake` | `/offer` |
| `dsp-ingress` | `POST /negotiations/{providerPid}/request` | `ContractRequestMessage` | `dsp_message`, `policy_intake` | `/offer` |
| `dsp-ingress` | `POST /negotiations/{pid}/events` | `ContractNegotiationEventMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /negotiations/{providerPid}/agreement/verification` | `ContractAgreementVerificationMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /negotiations/{pid}/termination` | `ContractNegotiationTerminationMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /negotiations/offers` | `ContractOfferMessage` | `dsp_message`, `policy_intake` | `/offer` |
| `dsp-ingress` | `POST /negotiations/{consumerPid}/offers` | `ContractOfferMessage` | `dsp_message`, `policy_intake` | `/offer` |
| `dsp-ingress` | `POST /negotiations/{consumerPid}/agreement` | `ContractAgreementMessage` | `dsp_message`, `policy_intake` | `/agreement` |
| `dsp-egress` | `POST /negotiations/{consumerPid}/agreement` | `ContractAgreementMessage` | `dsp_message`, `policy_intake` | `/agreement` |
| `dsp-ingress` | `POST /transfers/request` | `TransferRequestMessage` | `dsp_message`, `agreement_admission` | — |
| `dsp-ingress` | `POST /transfers/{pid}/start` | `TransferStartMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /transfers/{pid}/completion` | `TransferCompletionMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /transfers/{pid}/suspension` | `TransferSuspensionMessage` | `dsp_message` | — |
| `dsp-ingress` | `POST /transfers/{pid}/termination` | `TransferTerminationMessage` | `dsp_message` | — |

---

## Laboratory Mode (informative)

Features that make the system runnable on a laptop and in tests. They are not conforming in production.

| Feature | Purpose | Risk in production |
| --- | --- | --- |
| `did:key` Hub DID | No web server needed for the DID | No rotation: a new key is a new DID and every client must be reconfigured |
| PoC JSON draft compiler (`compiler: poc`, codes `POC_N1`–`POC_N5`) | Minimal drafts without the Profile Language | Not a normative draft format |
| Fake identity provider | Tokens for tests and demos | No real authentication |
| File clock | Replaying months of lifecycle in seconds | Time is not real |
| Self-signed TLS and `allow_insecure_localhost` | Local HTTPS and `did:web` over `http://localhost` | No real transport security |

---

## Changes from 0.3.0

- **Structure and naming.** English text; parts named semantically; invariants identified by slugs (`sync.*`, `package.*`, `proof.*`, `token.*`, `date.*`, `revoke.*`, `rule.*`, `config.*`, `pre.*`, `hub.*`); role names (Hub, Edge Client, Profile Compiler). The Profile Language is a separate document with its own closed catalog; `LIFECYCLE_*` move there.
- **Package.** `space-lock.json` is not part of the package; slot obligations and gates move into the manifest (`slots[]`); `profiles[]` is required with an `odrl` slot; the profile context has role `context`; the package format is defined here (no dependency on *Governance rev. 2*).
- **Synchronisation.** Package checks run before `sync.dates-valid`, which uses the lifecycle of each version's own manifest.
- **Listing membership.** An outgoing version stays in the listing until `ends + lease_margin + clock_skew`.
- **Dates.** An `initial` version is in force at P.
- **Hub context checks.** `BUNDLE_WITHOUT_SPACE`, `SPACE_BASE_URL_MISMATCH`, `PROFILE_BASE_URL_MISMATCH` enter the catalog.
- **`/pub`.** Profile routes under `/pub/{ns}/profiles/odrl/…`; `/pub/{ns}` targets the `odrl` profile context; slugs `packages` and `blobs` are reserved; `/.well-known/did.json` is served by the Hub.
- **Keys.** `did:web` in production; rotated keys stay published while needed.
- **Context.** `iss` and `sub` are scoped to `Steward`; validation report terms added.
- **Edge Client.** SHACL Core execution is mandatory; `validator` mode is normative; `null` PIDs in DSP errors.
- **Requirements added:** REQ-HUB-032 to 036, REQ-CLI-035 and 036.
