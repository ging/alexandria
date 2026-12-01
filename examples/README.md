# Examples

## Profiles

| Directory | What it shows |
| --- | --- |
| [mobility](mobility/) | The GreenCity profile used by the [tutorials](https://ging.github.io/alexandria/docs/tutorials/): version 1.0.0, the breaking 2.0.0, and the contract request, agreement and transfer messages sent to the Edge Client. |
| [parking](parking/) | A profile that uses every common feature of the language: adopted terms, IRI and literal signatures, a concept scheme and an explicit lifecycle. It is the running example of the [profile language reference](https://ging.github.io/alexandria/docs/vhub/profiles-dsl/). |
| [transport](transport/) | A bundle with two ODRL profiles, where the bound one adopts terms from the other. |

Compile any of them from the repository root:

```sh
./bin/alexandriac compile -vendor deploy/vendor -o /tmp/out examples/parking/profile.yaml
```

## Connecting an edge client

The edge client can forward requests itself or serve as a validator for an existing proxy. Both examples replay the same release cycle with a local Hub, identity provider and test connector, then check the decisions against the 29 expected results.

| Example | Who forwards the request? | Run from the repository root |
| --- | --- | --- |
| [Client as proxy](proxy/README.md) | The client checks the request and forwards its body to the connector. | `go run ./examples/proxy` |
| [Envoy with a validator](envoy/README.md) | Envoy asks the client for a decision, then forwards allowed requests. | `go run ./examples/envoy` |

Pass `-keep` to leave the processes running and print their addresses. Use `-v` for process logs, or `-bin-dir` to select an existing build. The Envoy example requires a local Envoy binary or Docker.

### What the validator can observe

In proxy mode the client sees the connector’s response. It can capture an agreement after a successful response and audit returned catalog entries. In validator mode it sees only the request. It captures the agreement when it allows the message, and the external proxy handles forwarding and response headers. The supplied Envoy configuration rejects traffic if it cannot reach the validator.

For the profiles and messages used in the web tutorial, see the [GreenCity exercise](https://ging.github.io/alexandria/docs/tutorials/).
