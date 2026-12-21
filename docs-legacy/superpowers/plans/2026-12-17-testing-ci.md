# Testing Strategy & GitHub Actions CI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Containerize the SvelteKit frontend, close priority PA4 test coverage gaps (`>= 70%` Go domain coverage, Playwright responsive/accessibility checks, `k6` load scripts), and implement the 4-workflow GitHub Actions CI pipeline (`backend.yml`, `frontend.yml`, `e2e.yml` with post-test image builds on `main`, and `perf.yml`).

**Architecture:** Modular 4-tier testing pipeline matching `prototype-v2` (`Go gateway` + 6 Go microservices + Postgres 18 + Redis 7.2 + SvelteKit `adapter-node`). Fast unit/integration checks run on changed-path pushes; full Docker Compose + Playwright E2E runs on PRs/merges to `main`; Docker image builds run only after E2E passes on `main`; `k6`/Lighthouse runs on-demand or weekly.

**Tech Stack:** Go 1.26, PostgreSQL 18, Redis 7.2, Node 22, pnpm 10.33.0, SvelteKit 3 (`adapter-node`), Vite+ (`vp`), Playwright, `@axe-core/playwright`, `k6`, Docker Compose, GitHub Actions.

**Spec:** [2026-12-17-testing-ci-design.md](../specs/2026-12-17-testing-ci-design.md)

## Global Constraints

- Target branch for development: `feat/testing-ci` (already checked out from `prototype-v2`).
- CI target branch for E2E and post-test Docker image builds: `main` only (not `prototype-v2`).
- `src/frontend` enforces `engine-strict=true` (`.npmrc`), `node: ^22.18.0 || ^24.11.0 || >=26.0.0`, `packageManager: pnpm@10.33.0`, and `onlyBuiltDependencies: [esbuild]` in `pnpm-workspace.yaml`.
- All Docker Compose services for `prototype-v2` must belong to `profiles: [prototype-v2]`.
- Do not modify unrelated existing comments/docstrings or bypass any checks.

---

### Task 1: Commit `docs-preview` Cleanup

**Files:**
- Remove (already deleted in working tree): `docs-preview/requirements/*`, `docs-preview/test/*`

- [ ] **Step 1: Verify working tree status**

Run: `git status --short`
Expected: Only deletions in `docs-preview/requirements/` and `docs-preview/test/`.

- [ ] **Step 2: Stage and commit cleanup**

```bash
git add -u docs-preview/
git commit -m "chore(docs): remove redundant docs-preview requirements and test drafts"
```

---

### Task 2: Frontend Dockerfile & `compose.yaml` Integration

**Files:**
- Create: `src/frontend/Dockerfile`
- Create: `src/frontend/.dockerignore`
- Modify: `compose.yaml:150-167`

- [ ] **Step 1: Create `src/frontend/.dockerignore`**

```dockerignore
node_modules
.svelte-kit
build
playwright-report
test-results
.env
```

- [ ] **Step 2: Create `src/frontend/Dockerfile`**

```dockerfile
FROM node:22-alpine AS deps
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.33.0 --activate
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
RUN pnpm install --frozen-lockfile

FROM deps AS build
ARG ORIGIN=http://127.0.0.1:3000
ENV ORIGIN=${ORIGIN}
COPY . .
RUN pnpm build

FROM node:22-alpine AS runtime
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.33.0 --activate
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
RUN pnpm install --prod --frozen-lockfile --ignore-scripts
COPY --from=build /app/build ./build
ENV HOST=0.0.0.0
ENV PORT=3000
ENV BACKEND_URL=http://gateway:8080
EXPOSE 3000
USER node
CMD ["node", "build/index.js"]
```

- [ ] **Step 3: Add `frontend` service to `compose.yaml`**

Add under `services:` (after `gateway`):

```yaml
  frontend:
    profiles: [prototype-v2]
    restart: unless-stopped
    build:
      context: ./src/frontend
      args:
        ORIGIN: ${FRONTEND_ORIGIN:-http://127.0.0.1:3000}
    environment:
      HOST: 0.0.0.0
      PORT: 3000
      BACKEND_URL: http://gateway:8080
    ports:
      - "127.0.0.1:${FRONTEND_PORT:-3000}:3000"
    networks: [prototype-services]
    depends_on:
      - gateway
```

- [ ] **Step 4: Validate Compose config and Docker build**

Run: `docker compose --profile prototype-v2 config --quiet && docker build -t portal67-frontend-test ./src/frontend`
Expected: Exits 0 with no errors.

- [ ] **Step 5: Commit**

```bash
git add src/frontend/Dockerfile src/frontend/.dockerignore compose.yaml
git commit -m "build(frontend): add Dockerfile and wire frontend into compose prototype-v2"
```

---

### Task 3: Backend Coverage Gate (`>= 70%`) & `backend.yml` Upgrade

**Files:**
- Modify: `.github/workflows/backend.yml:1-49`
- Test/Verify: `src/backend` via `go test -mod=readonly -race -coverprofile=coverage.out ./...`

- [ ] **Step 1: Run backend unit tests and inspect current domain package coverage**

Run from `src/backend`:
```powershell
go test -mod=readonly -coverprofile=coverage.out ./internal/auth/... ./internal/academics/... ./internal/documents/... ./internal/gateway/... ./internal/service/...
go tool cover -func=coverage.out | Select-Object -Last 1
```
Expected: Observe current total statement coverage % (and identify if any core package needs unit tests to reach `>= 70%`).

- [ ] **Step 2: Add targeted unit tests if total core domain coverage is below 70%**

If Step 1 reports `< 70.0%`, add unit tests in `src/backend/internal/academics/service_test.go` or `src/backend/internal/documents/` covering PA4 boundary cases (`DT-1`..`DT-4`, GPA rounding, score validation) until total core domain coverage is `>= 70.0%`.

- [ ] **Step 3: Update `.github/workflows/backend.yml`**

```yaml
name: Backend

on:
  push:
    paths: [src/backend/**, compose.yaml, .github/workflows/backend.yml]
  pull_request:
    paths: [src/backend/**, compose.yaml, .github/workflows/backend.yml]

permissions:
  contents: read

jobs:
  integration:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:18-alpine
        env:
          POSTGRES_PASSWORD: portal67_ci
        ports: ["5432:5432"]
        options: >-
          --health-cmd "pg_isready -U postgres"
          --health-interval 5s
          --health-timeout 3s
          --health-retries 10
      redis:
        image: redis:7.2-alpine
        ports: ["6379:6379"]
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 5s
          --health-timeout 3s
          --health-retries 10
    env:
      PORTAL67_TEST_DATABASE_URL: postgres://postgres:portal67_ci@127.0.0.1:5432/postgres?sslmode=disable
      PORTAL67_SPLIT_TEST_ADMIN_URL: postgres://postgres:portal67_ci@127.0.0.1:5432/postgres?sslmode=disable
      PORTAL67_TEST_REDIS_URL: redis://127.0.0.1:6379/0
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: src/backend/go.mod
          cache-dependency-path: src/backend/go.sum
      - name: Run tests with race detector and coverage
        working-directory: src/backend
        run: go test -mod=readonly -race -coverprofile=coverage.out ./...
      - name: Enforce >= 70% core domain statement coverage (NFR-13)
        working-directory: src/backend
        run: |
          go test -mod=readonly -coverprofile=domain.out ./internal/auth/... ./internal/academics/... ./internal/documents/... ./internal/gateway/... ./internal/service/...
          TOTAL=$(go tool cover -func=domain.out | awk '/^total:/ {gsub("%","",$3); print $3}')
          echo "Core domain statement coverage: ${TOTAL}%"
          awk -v cov="$TOTAL" 'BEGIN { if (cov + 0 < 70.0) { print "Coverage below 70% threshold"; exit 1 } }'
      - name: Go vet
        working-directory: src/backend
        run: go vet ./...
      - name: Validate Compose config
        run: docker compose --profile prototype-v2 config --quiet
```

- [ ] **Step 4: Commit**

```bash
git add .github/workflows/backend.yml src/backend/
git commit -m "ci(backend): enforce race detector and 70% domain coverage gate"
```

---

### Task 4: Frontend CI Workflow (`.github/workflows/frontend.yml`)

**Files:**
- Create: `.github/workflows/frontend.yml`

- [ ] **Step 1: Verify frontend checks pass locally**

Run from `src/frontend`:
```powershell
pnpm install --frozen-lockfile
pnpm lint
pnpm check
pnpm test
pnpm build
```
Expected: All commands exit 0.

- [ ] **Step 2: Create `.github/workflows/frontend.yml`**

```yaml
name: Frontend

on:
  push:
    paths: [src/frontend/**, .github/workflows/frontend.yml]
  pull_request:
    paths: [src/frontend/**, .github/workflows/frontend.yml]

permissions:
  contents: read

jobs:
  verify:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: src/frontend
    steps:
      - uses: actions/checkout@v4
      - uses: pnpm/action-setup@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: pnpm
          cache-dependency-path: src/frontend/pnpm-lock.yaml
      - run: pnpm install --frozen-lockfile
      - run: pnpm lint
      - run: pnpm check
      - run: pnpm test
      - run: pnpm build
      - name: Check gzipped client bundle size <= 450 KB (NFR-09)
        run: |
          TOTAL_BYTES=$(find build/client/_app/immutable -type f \( -name "*.js" -o -name "*.css" \) -exec gzip -c {} + | wc -c)
          echo "Gzipped client JS+CSS bytes: ${TOTAL_BYTES}"
          if [ "$TOTAL_BYTES" -gt 460800 ]; then
            echo "Bundle exceeds 450 KiB limit"
            exit 1
          fi
```

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/frontend.yml
git commit -m "ci(frontend): add lint, typecheck, unit test, and bundle size workflow"
```

---

### Task 5: Combined E2E Tests (Responsive + Accessibility) & `e2e.yml` with Post-Test Image Build

**Files:**
- Modify: `src/frontend/package.json` (add `@axe-core/playwright` devDependency)
- Create: `src/frontend/tests/browser/responsive-a11y.spec.ts`
- Create: `.github/workflows/e2e.yml`

- [ ] **Step 1: Add `@axe-core/playwright` to `src/frontend`**

Run from `src/frontend`:
```powershell
pnpm add -D @axe-core/playwright
```
Expected: `package.json` and `pnpm-lock.yaml` updated cleanly without interactive build-script prompts.

- [ ] **Step 2: Create `src/frontend/tests/browser/responsive-a11y.spec.ts`**

```typescript
import { test, expect } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

const VIEWPORTS = [
  { name: "mobile", width: 375, height: 812 },
  { name: "tablet", width: 768, height: 1024 },
  { name: "desktop", width: 1280, height: 800 },
];

test("sign-in and student portal render without horizontal overflow and pass WCAG 2.1 AA", async ({
  page,
}) => {
  await page.goto("/sign-in");
  for (const vp of VIEWPORTS) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow, `horizontal overflow on /sign-in at ${vp.name}`).toBe(false);
  }
  const signInA11y = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
    .analyze();
  expect(signInA11y.violations).toEqual([]);

  await page.getByLabel("Email", { exact: true }).fill("student1@portal67.test");
  await page.getByLabel("Password", { exact: true }).fill("portal67");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/student(?:/|$)/);

  for (const route of ["/student", "/student/registration", "/student/results"]) {
    await page.goto(route);
    for (const vp of VIEWPORTS) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth > window.innerWidth,
      );
      expect(overflow, `horizontal overflow on ${route} at ${vp.name}`).toBe(false);
    }
    const a11y = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
      .analyze();
    expect(a11y.violations, `WCAG violations on ${route}`).toEqual([]);
  }
});
```

- [ ] **Step 3: Create `.github/workflows/e2e.yml`**

```yaml
name: E2E & Release Images

on:
  pull_request:
    branches: [main]
    paths: [src/**, compose.yaml, .github/workflows/e2e.yml]
  push:
    branches: [main]
    paths: [src/**, compose.yaml, .github/workflows/e2e.yml]

permissions:
  contents: read
  packages: write

jobs:
  e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: src/backend/go.mod
          cache-dependency-path: src/backend/go.sum
      - uses: pnpm/action-setup@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: pnpm
          cache-dependency-path: src/frontend/pnpm-lock.yaml

      - name: Generate .env and signing keys
        run: |
          cp .env.example .env
          KEYS=$(cd src/backend && go run ./cmd/portalctl keygen)
          SIGNING=$(echo "$KEYS" | awk -F= '/^IDENTITY_SIGNING_KEY=/{print $2}')
          PUBLIC=$(echo "$KEYS" | awk -F= '/^IDENTITY_PUBLIC_KEYS=/{print $2}')
          sed -i "s|^IDENTITY_SIGNING_KEY=.*|IDENTITY_SIGNING_KEY=${SIGNING}|" .env
          sed -i "s|^IDENTITY_PUBLIC_KEYS=.*|IDENTITY_PUBLIC_KEYS=${PUBLIC}|" .env

      - name: Boot full Docker Compose stack and verify <= 60s startup (NFR-14)
        run: |
          START=$(date +%s)
          docker compose --profile prototype-v2 up --build -d
          for i in $(seq 1 60); do
            if curl -fsS http://127.0.0.1:8080/api/ready >/dev/null 2>&1 && curl -fsS http://127.0.0.1:3000/sign-in >/dev/null 2>&1; then
              END=$(date +%s)
              ELAPSED=$((END - START))
              echo "Stack ready in ${ELAPSED}s"
              exit 0
            fi
            sleep 1
          done
          docker compose --profile prototype-v2 logs --tail=80
          exit 1

      - name: Verify /api/health latency <= 50ms (NFR-12)
        run: |
          MS=$(curl -o /dev/null -s -w '%{time_total}' http://127.0.0.1:8080/api/health | awk '{printf "%d", $1 * 1000}')
          echo "/api/health latency: ${MS}ms"
          test "$MS" -le 50

      - name: Install Playwright and run browser E2E suite
        working-directory: src/frontend
        env:
          PLAYWRIGHT_BASE_URL: http://127.0.0.1:3000
        run: |
          pnpm install --frozen-lockfile
          pnpm exec playwright install --with-deps chromium
          pnpm test:browser

      - name: Upload Playwright artifacts on failure
        if: failure()
        uses: actions/upload-artifact@v4
        with:
          name: playwright-e2e-artifacts
          path: |
            src/frontend/test-results/
            src/frontend/playwright-report/

      - name: Tear down Compose stack
        if: always()
        run: docker compose --profile prototype-v2 down -v

  build-images:
    needs: e2e
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - name: Build and verify all service Docker images
        run: |
          docker compose --profile prototype-v2 build
```

- [ ] **Step 4: Commit**

```bash
git add src/frontend/package.json src/frontend/pnpm-lock.yaml src/frontend/tests/browser/responsive-a11y.spec.ts .github/workflows/e2e.yml
git commit -m "ci(e2e): add Playwright responsive/a11y tests and main-gated Compose E2E workflow"
```

---

### Task 6: Performance (`k6`) & Lighthouse Workflow (`.github/workflows/perf.yml`)

**Files:**
- Create: `tests/k6/registration-race.js`
- Create: `tests/k6/load-latency.js`
- Create: `.github/workflows/perf.yml`

- [ ] **Step 1: Create `tests/k6/registration-race.js` (`TC-15`, `NFR-04`)**

```javascript
import http from "k6/http";
import { check } from "k6";
import { Counter } from "k6/metrics";

const enrolled = new Counter("enrolled_200_201");
const rejected = new Counter("rejected_409");

export const options = {
  scenarios: {
    race_last_seat: {
      executor: "per-vu-iterations",
      vus: 50,
      iterations: 1,
      maxDuration: "30s",
    },
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const SECTION_ID = Number(__ENV.SECTION_ID || 1);

export default function () {
  const login = http.post(
    `${BASE}/api/auth/login`,
    JSON.stringify({ email: "student1@portal67.test", password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (login.status !== 200) return;

  const res = http.post(
    `${BASE}/api/enrollments`,
    JSON.stringify({ section_id: SECTION_ID }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status === 200 || res.status === 201) enrolled.add(1);
  if (res.status === 409) rejected.add(1);
  check(res, { "status is 200/201 or 409": (r) => r.status === 200 || r.status === 201 || r.status === 409 });
}
```

- [ ] **Step 2: Create `tests/k6/load-latency.js` (`TC-36`, `NFR-01`..`NFR-03`)**

```javascript
import http from "k6/http";
import { check } from "k6";

export const options = {
  scenarios: {
    sustained_reads: {
      executor: "shared-iterations",
      vus: 20,
      iterations: 1000,
      maxDuration: "60s",
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<300"],
    http_req_failed: ["rate<0.01"],
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";

export default function () {
  const res = http.get(`${BASE}/api/terms`);
  check(res, { "status 200": (r) => r.status === 200 });
}
```

- [ ] **Step 3: Create `.github/workflows/perf.yml`**

```yaml
name: Performance & Lighthouse

on:
  workflow_dispatch:
  schedule:
    - cron: "0 2 * * 0"

permissions:
  contents: read

jobs:
  perf:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: src/backend/go.mod
          cache-dependency-path: src/backend/go.sum
      - uses: grafana/setup-k6-action@v1

      - name: Boot Docker Compose stack
        run: |
          cp .env.example .env
          KEYS=$(cd src/backend && go run ./cmd/portalctl keygen)
          SIGNING=$(echo "$KEYS" | awk -F= '/^IDENTITY_SIGNING_KEY=/{print $2}')
          PUBLIC=$(echo "$KEYS" | awk -F= '/^IDENTITY_PUBLIC_KEYS=/{print $2}')
          sed -i "s|^IDENTITY_SIGNING_KEY=.*|IDENTITY_SIGNING_KEY=${SIGNING}|" .env
          sed -i "s|^IDENTITY_PUBLIC_KEYS=.*|IDENTITY_PUBLIC_KEYS=${PUBLIC}|" .env
          docker compose --profile prototype-v2 up --build -d
          for i in $(seq 1 60); do
            if curl -fsS http://127.0.0.1:8080/api/ready >/dev/null 2>&1 && curl -fsS http://127.0.0.1:3000/sign-in >/dev/null 2>&1; then
              exit 0
            fi
            sleep 1
          done
          exit 1

      - name: Run k6 load & concurrency checks
        run: |
          mkdir -p perf-results
          k6 run --summary-export=perf-results/load-latency.json tests/k6/load-latency.js
          k6 run --summary-export=perf-results/registration-race.json tests/k6/registration-race.js

      - name: Run Lighthouse CI on sign-in
        uses: treosh/lighthouse-ci-action@v12
        with:
          urls: |
            http://127.0.0.1:3000/sign-in
          uploadArtifacts: true
          temporaryPublicStorage: false

      - name: Upload k6 results for PA5
        if: always()
        uses: actions/upload-artifact@v4
        with:
          name: perf-k6-results
          path: perf-results/

      - name: Tear down Compose stack
        if: always()
        run: docker compose --profile prototype-v2 down -v
```

- [ ] **Step 4: Commit**

```bash
git add tests/k6/ .github/workflows/perf.yml
git commit -m "ci(perf): add k6 load/concurrency scripts and on-demand perf workflow"
```
