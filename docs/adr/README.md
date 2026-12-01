# Architecture decision records

The [decision index](https://ging.github.io/alexandria/docs/adr/) starts with the current Vocabulary Hub. Read [ADR 0011](../content/docs/adr/0011-vhub-v040-specification.mdx) for the decisions behind specification 0.4.

This directory contains the original records from the identity and wallet prototype.

| Record | Decision |
| --- | --- |
| [0001](0001-bounded-contexts-as-in-process-modules.md) | Organize bounded contexts as in-process modules |
| [0002](0002-one-configuration-document.md) | Use one configuration document |
| [0003](0003-key-material-lives-in-an-external-wallet.md) | Keep key material in an external wallet |
| [0004](0004-authentication-terminated-at-the-node.md) | Terminate authentication at the node |
| [0005](0005-tls-terminated-by-a-proxy-in-development-too.md) | Terminate TLS at a proxy in development |
| [0006](0006-one-image-three-deployment-shapes.md) | Run one image in three deployment environments |
| [0007](0007-unified-wallet-port-and-identityhub-adapter.md) | Provide a common wallet interface |
| [0008](0008-enriched-domain-models-mutation-queries-and-structured-errors.md) | Define domain operations and structured upstream errors |

When recording a new decision, use the [template](template.md), name the decision it supersedes and add it to the published index.
