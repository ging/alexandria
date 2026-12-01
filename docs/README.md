# Working on the documentation

The published site is [Alexandria on GitHub Pages](https://ging.github.io/alexandria/). The home page lives in [app/(home)/page.tsx](app/%28home%29/page.tsx). Guides and reference pages live under [content/docs](content/docs/). Each section’s `meta.json` sets its sidebar order.

## Preview a change

From the repository root, use Node.js 22 and pnpm 10. Run the following commands, then open `http://localhost:3000`.

```sh
cd docs
pnpm install --frozen-lockfile
pnpm dev
```

Write examples that readers can run from a named directory. Give the expected result and explain what it tells them. Use a Mermaid code fence for a sequence or relationship that is hard to follow in prose. Put a short description in a `%%` comment below the diagram declaration for screen readers.

## Build the Pages site

```sh
cd docs
pnpm types:check
pnpm build
```

The build produces static files under `docs/out/`. Links and assets use the `/alexandria` prefix on GitHub Pages. To preview at the root of a local server, use `BASE_PATH='' pnpm build` followed by `pnpm start`. The [deployment workflow](../.github/workflows/deploy-docs.yaml) builds and publishes the site on a push to `main`.

## Generated content

Three things are generated rather than written by hand, so edit their sources instead:

| Output | Source | Command |
| --- | --- | --- |
| `content/docs/vhub/error-catalog.mdx` | `spec/catalogs/*.tsv` | `python3 docs/scripts/error-catalog.py` |
| `public/openapi/*.yaml` | `spec/openapi/*.yaml` | Copied by `pnpm dev` and `pnpm build` |
| `postman/collections/` | `examples/mobility/` | `python3 postman/generate.py` |

The tutorials are meant to be run, not only read. After changing one, start a fresh lab and run its commands from top to bottom; the outputs shown on the page should match what you get.

The example bundles under `examples/` that the pages embed are compiled by `go test ./internal/dsl -run Example`, so a change to the language that breaks them fails CI.
