# Portal67 — Testing Strategy & GitHub Actions CI Design

**Date:** 2026-12-17  
**Target Branch:** `feat/testing-ci` (branched from `prototype-v2`)  
**Baseline:** [T02-PA4.pdf](../../../pa/PA4/T02-PA4.pdf), [compose.yaml](../../../compose.yaml), [routes.go](../../../src/backend/internal/routing/routes.go)

---

## 1. Objectives & Scope

Design a 4-tier testing pipeline (`Unit -> Integration -> Combined System/E2E -> Performance/Accessibility`) aligned with **PA4** (`TC-01`..`TC-45`, `DT-1`..`DT-7`, `NFR-01`..`NFR-15`), adapted to the actual `prototype-v2` architecture:

- **Actual `prototype-v2` stack:** Go `gateway` (`:8080`), 6 Go microservices (`identity`, `academic`, `grades`, `affairs`, `registration`, `notification`), `portalctl`, PostgreSQL 18, Redis 7.2, and SvelteKit (`adapter-node`) BFF using stateful SCS session cookies + Ed25519 internal service tokens (`X-Portal-Identity`).
- **Frontend containerization:** Add `src/frontend/Dockerfile` and `src/frontend/.dockerignore`, and wire `frontend` into `compose.yaml` under profile `prototype-v2`.
- **CI Trigger & Image Build Policy:**
  - Personal/feature branch pushes touching only `docs/`, `pa/`, or markdown files trigger **no** code/test workflows.
  - Code pushes on feature branches run only fast checks (`backend.yml` / `frontend.yml` via `paths` filters).
  - Heavy **Combined System / E2E** (`e2e.yml`) runs only on **Pull Requests** targeting `main` or `prototype-v2` (when `src/**` or `compose.yaml` changes) and on **merges (`push`)** into `main` / `prototype-v2`.
  - **Docker Image Build/Publish:** Only runs after all test gates pass on merge (`push`) to `main` or `prototype-v2` (or via manual `workflow_dispatch`), building and tagging backend + frontend images with Buildx cache (and optionally pushing to GHCR when enabled).

### Known Coverage Gaps (PA4 vs `prototype-v2`)
Per PA4 §2.1, features specified in PA4 that are not yet implemented in `prototype-v2` are explicitly tracked as **Coverage Gaps** for PA5 rather than blocked or faked:
- Grade sheet `submit` / `return` / `finalize` workflow (`TC-23`, `TC-24`)
- Term & section setup endpoints (`TC-28`, `TC-29`)
- Announcement broadcast (`TC-33`)
- Institutional OAuth/SSO callback (`TC-40`)
- Request `REQUIRES_INFORMATION` clarification flow (`TC-42`)
- Client-side JWT 901s expiry (`TC-43`) — mapped equivalently to SCS session expiry + Ed25519 60s internal token expiry tests.

---

## 2. Frontend Containerization (`src/frontend/Dockerfile` & `compose.yaml`)

### 2.1 `src/frontend/Dockerfile`
Multi-stage build using `node:22-alpine` (matching `engines.node` in `src/frontend/package.json` and `engine-strict=true` in `src/frontend/.npmrc`):
1. **`deps` stage:**
   - Enable `corepack` and activate `pnpm@10.33.0`.
   - Copy `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `.npmrc`.
   - Run `pnpm install --frozen-lockfile`. Because `pnpm-workspace.yaml` declares `onlyBuiltDependencies: [esbuild]`, `pnpm` automatically approves `esbuild` build scripts non-interactively without hanging in Docker/CI.
2. **`build` stage:**
   - Copy source files, accept `ARG ORIGIN=http://127.0.0.1:3000`, export `ENV ORIGIN=${ORIGIN}`.
   - Run `pnpm build` (produces `build/` via `@sveltejs/adapter-node`).
3. **`runtime` stage:**
   - Fresh `node:22-alpine`, activate `pnpm@10.33.0`, copy `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `.npmrc`, run `pnpm install --prod --frozen-lockfile --ignore-scripts` (or copy pruned prod `node_modules`), copy `build/`.
   - Expose `3000`, default `HOST=0.0.0.0`, `PORT=3000`, `BACKEND_URL=http://gateway:8080`, run `node build/index.js`.

### 2.2 `src/frontend/.dockerignore`
Exclude `node_modules`, `.svelte-kit`, `build`, `playwright-report`, `test-results`, `.env`.

### 2.3 `compose.yaml` Addition
Add `frontend` service under `profiles: [prototype-v2]`:
- `build: { context: ./src/frontend, args: { ORIGIN: "${FRONTEND_ORIGIN:-http://127.0.0.1:3000}" } }`
- `environment: { HOST: "0.0.0.0", PORT: "3000", BACKEND_URL: "http://gateway:8080" }`
- `ports: ["127.0.0.1:${FRONTEND_PORT:-3000}:3000"]`
- `depends_on: [gateway]`

---

## 3. Four-Tier Testing Architecture

### Tier 1: Unit Tests (Fast, No External Services)
- **Backend (`go test`):**
  - Domain rules & boundaries (`DT-1`..`DT-7`): score precision/range (`0.0–10.0`), GPA rounding & retaken course rules, registration window `±1s` (GMT+7), timetable overlap (`09:09` vs `09:10`), Argon2id hashing, Ed25519 token signing/verification, login rate-limiter (`5` per identifier / `30` per IP / `15m`).
- **Frontend (`pnpm test` -> `vp test run`):**
  - Zod form schemas (`auth`, `academics`, `documents`, `tuition`), domain utilities (`domain.ts`), server API/form helpers (`client.test.ts`, `forms.test.ts`).

### Tier 2: Integration Tests & Coverage Gate
- **Backend + PostgreSQL 18 + Redis 7.2:**
  - Schema/role isolation & split migration (`split_integration_test.go`).
  - Redis Lua seat reservation & **50-goroutine concurrency race** on 1 remaining seat and 0 remaining seats (`TC-15`, `NFR-04`).
  - Outbox persistence rollback & Redis Streams relay retry / DLQ (`TC-35`, `NFR-11`).
  - Gateway proxy, session cache/revocation, RBAC & cross-tenant IDOR (`TC-06`, `NFR-07`).
  - API contract tests (`OpenAPI` route parity + `TC-01`..`TC-31` on implemented endpoints).
- **Coverage Gate (`NFR-13`):**
  - Run `go test -mod=readonly -race -coverprofile=coverage.out ./...`.
  - Enforce **>= 70% statement coverage** across core domain packages (`internal/auth`, `internal/academics`, `internal/documents`, `internal/gateway`, `internal/service`).

### Tier 3: Combined System / E2E (Docker Compose + Playwright)
- Boot full stack with `docker compose --profile prototype-v2 up --build -d` (`db`, `redis-v2`, `migrate-v2`, 6 Go services, `gateway`, `frontend`).
- **Startup & Health Gates:**
  - Measure time until `http://127.0.0.1:8080/api/ready` returns `200` (**<= 60s**, `TC-39` / `NFR-14`).
  - Measure `/api/health` response time (**<= 50ms**, `TC-45` / `NFR-12`).
- **Browser E2E (`tests/browser/` via Playwright):**
  - Multi-role workflows against `http://127.0.0.1:3000`: Student (login, registration, timetable, results, tuition, document requests), Lecturer (sections, grade entry), Staff (request decisions, tuition charges/payments).
  - Responsive layout check (`scrollWidth <= innerWidth`) at `375x812`, `768x1024`, `1280x800` + `@axe-core/playwright` WCAG 2.1 AA check (`TC-34`, `NFR-08`, `NFR-10`).

### Tier 4: Performance & Lighthouse (On-Demand / Scheduled)
- **`k6` scripts (`tests/k6/`):**
  - `TC-15`: 50 concurrent VUs competing for 1 seat (0 over-allocations).
  - `TC-36`: 1,000 sustained GETs + 100 concurrent VUs (`NFR-01`..`NFR-03`).
  - `TC-37`: Registration CPU saturation fault-isolation check (`NFR-15`).
- **Lighthouse CI (`TC-44`, `NFR-09`, `NFR-10`):**
  - Verify gzipped JS+CSS bundle <= 450 KB, 4G FCP <= 1.5s, Accessibility >= 95.

---

## 4. GitHub Actions CI Workflows (Approach 1)

| Workflow | Trigger | Jobs & Purpose |
| :--- | :--- | :--- |
| **`.github/workflows/backend.yml`** *(updated)* | `push` (any branch) & `pull_request` when `src/backend/**`, `compose.yaml`, or `backend.yml` changes | Postgres 18 + Redis 7.2 services; `go test -race -coverprofile`; >= 70% domain coverage gate; `go vet`; `docker compose --profile prototype-v2 config --quiet`. |
| **`.github/workflows/frontend.yml`** *(new)* | `push` (any branch) & `pull_request` when `src/frontend/**` or `frontend.yml` changes | Node 22 + pnpm 10.33.0 (cached); `pnpm install --frozen-lockfile`; `pnpm lint`; `pnpm check`; `pnpm test`; `pnpm build` + bundle size check. |
| **`.github/workflows/e2e.yml`** *(new)* | `pull_request` & `push` to `[main, prototype-v2]` when `src/**`, `compose.yaml`, or `e2e.yml` changes | **Job 1 (`e2e`):** `portalctl keygen` -> `docker compose --profile prototype-v2 up --build -d` -> `NFR-14`/`NFR-12` checks -> Playwright E2E + Axe-core -> upload Playwright report on failure.<br>**Job 2 (`build-images`, `needs: e2e`, only on `push` to `main`/`prototype-v2`):** build & tag all 7 backend images + `frontend` image with Docker Buildx GHA cache (ready for GHCR push). |
| **`.github/workflows/perf.yml`** *(new)* | `workflow_dispatch` & weekly `schedule` | Boot Compose stack -> run `k6` (`TC-15`, `TC-36`, `TC-37`) + Lighthouse CI (`TC-44`) -> upload report artifacts for PA5. |

### Why this Trigger Matrix Fits
- **Docs-only commits (`docs/`, `pa/`, `*.md`):** Zero code/E2E workflows run.
- **Personal feature branches:** Only the fast workflow (`backend.yml` or `frontend.yml`) matching changed files runs (~1–2 min).
- **Pull Requests to `main` / `prototype-v2`:** Full `backend.yml` + `frontend.yml` + `e2e.yml` gate must pass before merge.
- **Merge (`push`) to `main` / `prototype-v2`:** Runs tests and builds final Docker images only after E2E passes.
