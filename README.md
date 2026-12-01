# Alexandria Vocabulary Hub

![Alexandria](docs/static/banner.png)

[![CI](https://github.com/ging/alexandria/actions/workflows/ci.yaml/badge.svg)](https://github.com/ging/alexandria/actions/workflows/ci.yaml) · [Documentation](https://ging.github.io/alexandria/) · [Apache 2.0 license](LICENSE)

A data space only works if its participants agree on what the words mean. When GreenCity shares bike and scooter telemetry with partner apps, everyone needs the same definition of "share telemetry", the same list of regions, the same JSON shape for a policy and the same rules for when a term stops being valid. Alexandria is where a data space writes those definitions down, versions them and publishes them.

A steward describes the space in a short YAML language: an ODRL profile with the space's own actions and constraints, and a space profile that says which profiles and external standards apply to which messages. The compiler turns that YAML into the artifacts other tools consume: an RDF vocabulary, a JSON-LD context, a JSON Schema, SHACL shapes and a readable specification page. The Hub reviews each change, decides whether it is a patch, a compatible change or a breaking one, signs the release and serves every file at a stable URL. Participants who want to enforce the rules on their own traffic run an Edge Client next to their connector, which checks Dataspace Protocol messages against a verified local copy.

Alexandria implements the [Vocabulary Hub](docs/internal/spec/vocabulary-hub-0.4.md) and [Profile Language](docs/internal/spec/profile-language-0.4.md) specifications, version 0.4. The language identifier in a YAML file is `alexandria.profiles/v1`.

```mermaid
flowchart TB
    YAML["Space and ODRL profiles in YAML"] -->|alexandriac| Art["Vocabulary, context, JSON Schema, SHACL, spec page"]
    YAML -->|draft, review, approve| Hub["alexandria-server: versioned, signed releases"]
    Vocab["Hosted and proxied vocabularies"] --> Hub
    Hub -->|stable URLs under /pub| Tools["Any consumer: connectors, validators, catalogs, people"]
    Hub -->|signed listing and packages| Edge["alexandria-client next to a connector"]
```

## Compile a profile

The quickest way to see what Alexandria produces is to compile the GreenCity example. You need Make and the Go version in [go.mod](go.mod).

```sh
make build
./bin/alexandriac compile -vendor deploy/vendor -o /tmp/greencity examples/mobility/profile.yaml
```

The output directory holds the mobility profile's `vocab.ttl`, `context.jsonld`, `schema.json`, `shapes.ttl` and `spec.html`, together with a pinned copy of the Dataspace Protocol schema the space binds to. Open `spec.html` in a browser to read the profile as a specification.

## Watch a release change over time

```sh
make demo
```

The demo starts a Hub, an Edge Client, a local identity provider and a test connector. It publishes a profile, replaces it with a breaking version and moves a simulated clock forward across the grace window. Each row shows how the client treats the same request on a different date. A successful run ends with:

```text
F6 scenario completed: 29/29 rows verified.
```

Look for the rows labelled `m2 ex:access`. While both versions are in force, the client forwards that request with a `VERDICT_NOT_IN_HEAD` warning that names the date the old version stops accepting it. After that date the same request gets HTTP 400. An agreement made under the old version keeps working until the version is revoked.

## Learn it step by step

The [GreenCity tutorials](https://ging.github.io/alexandria/docs/tutorials/) take you from a YAML file to a published release, then through a breaking change. The [quickstart](https://ging.github.io/alexandria/docs/getting-started/quickstart/) explains how to keep a local lab running and inspect it in the web Console. The identity provider, credentials and certificates in the lab are for local use only.

For an interactive version, run `make tutorial` and open the first notebook in JupyterLab. The [notebook guide](tutorial/README.md) describes the five exercises. The Spanish manual [*Alexandria en la práctica*](tutorial/manual/alexandria-en-la-practica.pdf) follows an energy data space from its first profile to SHACL validation and includes the files used in each chapter.

## Deploy or extend it

Use the [Docker Compose guide](deploy/docker/README.md) for a Hub with PostgreSQL and Keycloak, or the [Kubernetes guide](deploy/k8s/README.md) for a local kind cluster. Both can add an Edge Client and a test connector. The [proxy and Envoy examples](examples/README.md) show the two ways a client can sit in front of a connector.

The [reference](https://ging.github.io/alexandria/docs/vhub/) covers the profile language, the Hub and the client. To work on the code, start with the [architecture](https://ging.github.io/alexandria/docs/architecture/) and the [testing guide](https://ging.github.io/alexandria/docs/development/testing-and-ci/).
