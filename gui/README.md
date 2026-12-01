# Alexandria Console

The console provides a browser view of the Hub and edge client. Use the Hub workspace to publish a profile, and the client workspace to inspect the resulting package, try a rule or trace a verdict. The [console guide](https://ging.github.io/alexandria/docs/vhub/console/) walks through each workspace.

## Run it alongside the lab

Start the backend processes as described in the [quickstart](https://ging.github.io/alexandria/docs/getting-started/quickstart/). From the repository root, run:

```sh
make gui-dev
```

Open `http://localhost:5273/`. Vite proxies browser requests to the local processes. Override these defaults in `gui/.env.local` using the [environment example](.env.example).

| Variable | Default upstream | Browser path |
| --- | --- | --- |
| `ALEXANDRIA_HUB_URL` | `https://127.0.0.1:8443` | `/api/hub` |
| `ALEXANDRIA_CLIENT_ADMIN_URL` | `http://127.0.0.1:9090` | `/api/client` |
| `ALEXANDRIA_OIDC_ISSUER` | `http://127.0.0.1:9400` | `/api/idp` |

## Embed the console

```sh
make build-gui
```

Start the rebuilt binaries to serve the Hub workspace at `https://127.0.0.1:8443/ui/` and the client workspace on the admin listener at `http://127.0.0.1:9090/ui/`. The frontend runs in the browser. Node.js is needed only for development and building.

## Sign in

In the Hub workspace, open **Identity** and choose **Sign in with OIDC**. The browser uses Authorization Code with PKCE. The development callback is `http://localhost:5273/auth/callback`. For an embedded console, register `{hub-base}/ui/auth/callback` with the issuer and open the console on the configured Hub origin. The Hub checks the issuer, audience and permissions on each management request.

In the lab, sign in as `ana` to create a namespace and appoint a steward. Use `sergio` to work in that namespace after the appointment. You can also paste a laboratory access token. Saved identities use this origin’s browser storage. The client admin listener is unauthenticated and is intended for a trusted network.

## Work on the frontend

Run `pnpm typecheck` or `pnpm build` from this directory. The API clients and OIDC flow are in [src/lib](src/lib/), shared controls are in [src/components](src/components/), and workspace views are in [src/routes](src/routes/).
