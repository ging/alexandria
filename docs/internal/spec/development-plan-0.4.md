# Development Plan — Specification 0.4

Implementation status of `decisions-0.4.md` in the reference implementation (branch `feat/spec-0.4`, base `e88235b`). Every item marked done has tests; `go test ./...` passes.

## Done

| Area | What changed | Where |
| --- | --- | --- |
| Phases | `N1`–`N5` renamed `syntax`, `structure`, `resolution`, `evolution`, `artifacts`; finding field `phase`; a phase runs only if the earlier ones passed | `internal/dsl/findings.go`, `compile.go` |
| Language removals | `extra_turtle`, right-operand aliases, `enforcement`/Cedar, gates `pdp_load` and `credential_presentation`, `conformance_required`, major version 0 | `internal/dsl/schema.json`, emitters |
| Language additions | `term_prefix`, `in_scheme` + compile-time `scheme`, `min_grace_window` in the schema, internal bindings without ranges (`BINDING_VERSION_MISMATCH`) | `internal/dsl` |
| Evolution table | Profile `base_url` MAJOR; obligations per the expand/restrict rule; `TERM_MEANING_CHANGED`; `SPACE_ID_CHANGED`; `VENDORED_CONTENT_CHANGED` (Hub: previous manifest digests; CLI: `-previous-lock`) | `internal/dsl/diff.go`, `compile.go`, `cmd/alexandriac` |
| Unbound profiles | Every bundle profile must be bound or adopted from by a bound profile; F6 1.0.0 marks `ex:access` deprecated from the start | `internal/dsl/compile.go`, `conformance/f6/drafts` |
| Package | `slots[]` in the manifest credential; `profiles[]` required with an `odrl` slot; profile context role `context`; `profile/slots.json` removed | `internal/core/pkgv`, `spec/schemas/manifest.schema.json`, both compilers |
| Hub URLs | `SPACE_BASE_URL_MISMATCH`, `PROFILE_BASE_URL_MISMATCH`, `BUNDLE_WITHOUT_SPACE`; `/pub/{ns}` → `odrl` context; `/pub/{ns}/profiles/odrl/{token}/…` routes; reserved slugs `packages`, `blobs` | `compiler_dsl`, `app/publication.go`, `http_pub` |
| Listing | Outgoing version listed until `ends + lease_margin + clock_skew` | `internal/core/lifecycle/listing.go` |
| Trust | DID document at `/.well-known/did.json` for `did:web` with active and `signing.retained_keys` (Multikey) | `internal/server/module.go`, `http_pub`, `deploy/server.schema.json` |
| Context A.5 | `iss`/`sub` scoped to `Steward`; validation report terms; `slots`, `obligation` | `spec/schemas/context.jsonld` |
| SHACL | goRDFlib v0.10.8 behind `internal/core/shacl`; `json-gold` v0.9.1 upstream (trustbloc fork dropped); Edge Client executes shapes with severities and `shacl: enforce|warn|off`; compiler checks Turtle, SHACL Core only and JSON Schema ↔ SHACL parity | `internal/core/shacl`, `internal/core/jsonld`, `internal/client/adapters/evaluator`, `internal/dsl/parity.go` |
| Catalogs | `spec/catalogs/hub-codes.tsv` (72) and `language-codes.tsv` (43), embedded copies checked byte for byte | `internal/core/codes` |
| Conformance | Hub: 80 Go negative cases (72 + 8 `LIFECYCLE_*`); language: data corpus `conformance/corpus/language/` (42 cases; `PARITY_MISMATCH` exercised by a unit test); traceability 88/88 requirements | `conformance/` |
| Requirements | `spec/requirements.tsv` regenerated from the Hub document (REQ-HUB-032…036, REQ-CLI-035…036) | `spec/requirements.tsv` |
| Console | Model and templates follow the language 0.4; profile `base_url` derived as `{hub}/pub/{ns}/profiles/odrl/{token}` | `gui/src` |
| Docs | ADR 0011; `profiles-dsl`, `error-catalog`, `client`, `server`, `conformance`, `configuration` pages | `docs/content/docs` |
| Manual | Spanish manual re-executed end to end and rebuilt (94 pages) | `docs/internal/manual` |

## Pending

1. **Hub negative cases as data.** The language corpus is language-neutral; the Hub and Edge Client cases are still Go closures (`conformance/negative_test.go`). Converting them needs a runner that drives an HTTP Hub and client from a declarative script.
2. **w3id.org registration** of `https://w3id.org/alexandria-vhub/` (external action; self-hosted mode remains).
3. **Second SHACL engine in CI** (pySHACL harness) for an independent parity check.
4. **Tutorial pages and notebooks** (`docs/content/docs/tutorials/*.mdx`, `tutorial/*.ipynb`) still describe 0.3.0 (N1–N5, ranges, `0.x` versions).
5. **Rotation runbook**: `signing.retained_keys` is configuration; there is no command to rotate a key.
6. **Open details** from the SHACL review: `shacl-union.ttl` form; set-operator cardinality; `odrl:consequence`/`odrl:remedy` targets.
