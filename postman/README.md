# Postman collections

Two collections in Postman's version-control format follow the GreenCity Mobility tutorials against a local lab:

| Collection | What it covers |
| --- | --- |
| `collections/Alexandria-Server` | Namespaces, stewards, vocabularies, releases 1.0.0 and 2.0.0, published files, events, errors and revocation on the Hub. |
| `collections/Alexandria-Client` | Status, synchronization, rules, explain, DSP traffic and agreements on the Edge Client. |

Every request has a test script. The environment `environments/alexandria-local.environment.yaml` holds the lab addresses and three tokens you mint yourself:

```bash
./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub ana --admin   # adminToken
./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub sergio        # stewardToken
./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub eve           # unprivilegedToken
```

Turn off SSL certificate verification in Postman for the lab certificate. Run the folders in order on a fresh lab, moving the lab clock between them as each folder's description says. The [OpenAPI and Postman page](https://ging.github.io/alexandria/docs/development/openapi/) has the full sequence.

The collections are generated from the example files in `examples/mobility/`, so the bodies match the tutorials exactly. The OpenAPI descriptions of both APIs are in `spec/openapi/`.
