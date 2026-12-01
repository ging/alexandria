# Future Work

Topics deliberately left out of specification 0.4. None blocks 0.4; each lists what happens today and what a later version could do.

## Hub key compromise and root of trust

**Today.** Every listing, record and manifest is trusted because it carries a proof by a key in the Hub DID document. Nothing sits above that document: no space root, no threshold of signatures, no external transparency log (removed in 0.3.0). A stolen key can sign false listings and packages that clients accept until the key is removed from the DID document; clients stop accepting it within `trust.did_ttl` once it is removed.

**Later.** Options to study: threshold signatures (k of n Hub keys), a space root key held offline that certifies Hub keys, witnesses or a transparency log for manifest digests, and `did:webvh` for key history.

## Deletion and expiry of registered agreements

**Today.** The Edge Client keeps every registered agreement forever and retains the package of its version while the agreement exists. The registry grows without bound and a finished agreement cannot be removed.

**Later.** An administration endpoint to delete an agreement, an optional `retention.agreement_ttl`, or expiry derived from the agreement's own temporal constraints; in all cases the package is released when no agreement references it.

## Vendored profiles per namespace

**Today.** Vendored copies of external specifications (DSP 2025-1, DCAT-AP, GeoDCAT) live in a server-wide directory controlled by the operator; every namespace sees the same copies and adding one requires a deployment change.

**Later.** A Hub resource for vendored profiles per namespace (several files with role and `url`, immutable revisions), so that each steward manages the copies of their space. Bindings do not change.

## Cedar projection

**Today.** Removed from the Profile Language in 0.4 together with `enforcement`.

**Later.** If a policy decision point integration returns, the projection of signed left operands to Cedar (`cedar-mapping.json`, `cedar.schema`) can be reintroduced as a separate artefact family.

## Active catalog audit

Closed in 0.4 (passive audit only). Recorded here because a later version could let the Edge Client request its own connector's catalog with a DSP identity of its own.
