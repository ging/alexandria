# Profile Language negative corpus

One directory per code of `spec/catalogs/language-codes.tsv`. Each holds the smallest input that raises that code and no other error.

| File | Content |
| --- | --- |
| `bundle.yaml` | Sources compiled together (a YAML stream) |
| `previous.yaml` | Sources of the previous release, for the evolution phase (optional) |
| `vendor/` | Vendor directory: `<slot>/<version>/vendor.json` and its files (optional) |
| `previous-digests.json` | Package path → hex SHA-256 of the previous release (optional) |
| `expected.json` | `errors`: the exact set of error codes; `warnings`: codes that must appear among the warnings |

A Profile Compiler conforms when it reports exactly `errors` and at least `warnings` for every case. `PARITY_MISMATCH` has no case: it guards the compiler against its own artefacts disagreeing and no input of a correct compiler raises it; a unit test of the reference implementation exercises it.
