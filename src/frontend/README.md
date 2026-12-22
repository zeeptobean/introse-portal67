# Portal67 frontend

SvelteKit 3, Svelte 5, TypeScript, Vite+, Zod 4, and Superforms 3. Pages render on the server, and all Go API calls originate from server-only modules. The [design package](../../docs/design/ui-ux/portal67-experience-design.md) defines the product flows and visual tokens. Start with the [architecture guide](docs/architecture.md) when contributing.

## Run locally

For the full demo, run `docker compose up --build -d` from the repository root and open [Portal67](http://127.0.0.1:3000/login).

For live frontend edits, use the Node.js and pnpm versions in [package.json](package.json). Start the [backend](../backend/README.md) in one terminal from the repository root.

```sh
cd src/backend
docker compose up --build -d
```

Once [the gateway is ready](http://127.0.0.1:8080/api/ready), open a second terminal at the repository root.

```sh
cd src/frontend
pnpm install --frozen-lockfile
pnpm dev
```

Open [the sign-in page](http://localhost:5173/login). Sign in with student ID `24120001`, lecturer ID `GV0001` or staff ID `NV0001`. All [demo accounts](../backend/db/seeds/00001_demo_users.sql) use the password `portal67`. Stop the dev server with Ctrl+C and run `docker compose down` in the backend terminal when finished.

### Frontend configuration

To override defaults, copy [`.env.example`](.env.example) to `src/frontend/.env`. Keep the backend credentials in `src/backend/.env`.

- **Local dev server** — `BACKEND_URL` defaults to `http://127.0.0.1:8080`. Change it if you publish the gateway on another port. Use an HTTP(S) origin without credentials, a path or a query.
- **Full Compose stack** — [the frontend service](compose.full.yaml) uses `http://gateway:8080` internally. `FRONTEND_PORT` defaults to `3000` and `FRONTEND_ORIGIN` defaults to `http://127.0.0.1:<port>`. Rebuild from the root after changing either. The browser origin must match the build.

Browser forms submit to SvelteKit actions, which validate input and call Go. Go issues a 15-minute JWT access token and a 7-day refresh token. SvelteKit keeps them in the HttpOnly, Secure, SameSite=Strict cookies `portal67-access` and `portal67-refresh`, sends the access token to Go as a Bearer header, and refreshes it once per request when Go answers 401. Page data never contains either token. Use `localhost` for local development and HTTPS for deployment.

For per-client login rate limits, set `GATEWAY_TRUSTED_PROXY_CIDRS` in the backend Compose configuration to the immediate SvelteKit server addresses. For a gateway running directly on the host, use `TRUSTED_PROXY_CIDRS`. SvelteKit overwrites `X-Forwarded-For`. Go ignores this header from untrusted peers or when it contains multiple addresses.

### Checks and builds

```sh
pnpm check       # Svelte and TypeScript diagnostics
pnpm lint        # Vite+ formatting, lint and type checks
pnpm format      # Vite+ formatting, including Svelte files
pnpm test        # Domain and API recovery contract tests
pnpm test:browser # Planned Playwright E2E script (not yet configured in package.json; skipped in e2e.yml)
pnpm build       # Production build
pnpm preview     # Preview the production build locally
```

## Production Node server

The project uses `adapter-node`. Set the canonical public `ORIGIN` **when building** (SvelteKit 3 uses `paths.origin`, not adapter-node's former runtime `ORIGIN` setting). For example, in PowerShell:

```powershell
$env:ORIGIN='https://portal.example.com'
pnpm build
$env:BACKEND_URL='http://127.0.0.1:8080'
$env:HOST='127.0.0.1'
$env:PORT='3000'
node build/index.js
```

Put an HTTPS reverse proxy in front of the Node server and keep Go reachable from Node. The browser no longer needs access to Go. Production Node does not load `.env` automatically; export runtime variables or use Node's `--env-file=.env` option.

Without a fixed build-time `ORIGIN`, adapter-node assumes HTTPS and derives the host from the request. Behind a trusted ingress, configure `PROTOCOL_HEADER`, `HOST_HEADER`, and any client-address settings according to the [Node adapter documentation](https://svelte.dev/docs/kit/adapter-node). Never disable CSRF checks to work around an origin mismatch.

For a local production-build smoke test, build with `ORIGIN=http://localhost:4173`, then run Node on port 4173. Once `test:browser` is configured in `package.json`, the browser suite will accept `PLAYWRIGHT_BASE_URL` and optional `PLAYWRIGHT_CHANNEL=msedge` (otherwise install Chromium once with `pnpm exec playwright install chromium`). Browser tests write synthetic requests, payments, charges, and grades; run them only against an isolated seeded database.

## Workspaces

- Students: Today, registration and section previews, classes/grid and exams, estimated GPA, tuition ledger, and document submission/history.
- Lecturers: assigned sections, validated batch grade entry, changed/hidden row counts, and saved grade history.
- Staff: request queue and final decisions; student lookup; charge creation; payment creation, correction, voiding, and history.

Accounts have one role. The API enforces authorization; frontend role guards provide navigation and recovery. See [validation evidence and remaining limitations](docs/validation.md).
