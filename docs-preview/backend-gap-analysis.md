# Backend Alignment & Gap Analysis (`src/backend` vs. `pa/` & `docs-preview/`)

> **Back to:** [Documentation Hub (`README.md`)](README.md)  
> **Baseline:** `main@da8c0be` (21 Dec 2026)  
> **Purpose:** Evidence-based audit comparing the live `src/backend/` implementation (plus `compose.yaml` and `.github/workflows/`) against the `pa/` deliverables (`T02-PA0.pdf`–`T02-PA4.pdf`) and the target specifications in `design/architecture/`.

> **Note on placement:** This audit lives at the documentation root (`backend-gap-analysis.md`) rather than inside `design/architecture/` because it tracks current implementation drift against the target design, not the target architecture itself.

---

## 1. Areas Now Aligned with PA Specifications

Earlier pre-alignment drafts flagged many domain features as missing. Re-checking the live source code confirms the following are **now implemented**:

| Area | Verified Implementation | Evidence |
| :--- | :--- | :--- |
| **RS256 JWT Authentication** | `identity-service` exclusively holds `signing_keys:/app/private:ro` to sign RS256 access tokens; `gateway` verifies with `verification_keys:/app/public:ro` and checks the Redis deny-list. | `src/backend/compose.yaml`, `internal/gateway/gateway.go` |
| **Argon2id Parameters (`NFR-05`)** | `64 MiB` memory, `3` iterations, `2` lanes; automatically flags legacy `19 MiB` hashes for re-hashing. | `internal/auth/password.go` |
| **RBAC Roles (`FR-03`)** | All **5 roles** present (`STUDENT`, `LECTURER`, `ACADEMIC_STAFF`, `AFFAIRS_STAFF`, `SYSTEM_ADMIN`), plus `section_lecturers` co-teaching roles. | `db/migrations/00012_roles.sql`, `00013_section_lecturers.sql` |
| **Redis Lua Seat Engine (`ADR-007`)** | Embedded Lua scripts (`seat_reserve.lua`, `seat_load.lua`, `seat_settle.lua`) with integration tests (`TestRedisSeatEngine` covering `TC-14`, `TC-15`). | `internal/academics/redis_seats.go` |
| **Non-Blocking Conflicts (`BR-03`, `ADR-004`)** | Preview and registration succeed and attach `warning: "CONFLICT_DETECTED"` with `conflicts`. | `internal/academics/model.go`, `registration.go` |
| **Grade Precision (`BR-09`, `TC-19`)** | `NUMERIC(3,1)` on `grades` and `grade_revisions`, rejecting rounding. | `db/migrations/00021_reject_grade_rounding.sql` |
| **Document Request Workflow (`FR-21`–`FR-23`)** | All **14 request types** and **6 states** (`SUBMITTED`, `UNDER_REVIEW`, `REQUIRES_INFORMATION`, `APPROVED`, `REJECTED`, `COMPLETED`), plus `request_revisions` and `request_attachments`. | `db/migrations/00017_request_workflow.sql`, `00029_request_evidence.sql` |
| **Academic Organization & Grade/Appeal Tables** | `faculties`, `departments`, `program_types`, `programs`, `lecturers`, `students`, `classrooms`, `section_schedules`, `registration_windows`, `cross_registration_petitions`, `planner_drafts`, `planner_items`, `grade_sheets`, `grade_components`, `component_grades`, `grade_corrections`, `appeal_windows`, `grade_appeals`, `announcements`, `refresh_tokens`, `operations`, `personal_profiles`. | `src/backend/db/migrations/00015`–`00039_*.sql` |
| **Post-PA3 Extensions (PR #22 / #33)** | Owner-only `identity.personal_profiles` (`GET`/`PUT /api/auth/me/profile`, optimistic concurrency `version`, `409 Conflict`, `Cache-Control: no-store`); `GradeSheet` includes `students`, `bands`, `return_reason`; grades include `appeal_closes_at`; typed request templates response schema. | `internal/auth/profile.go`, `internal/academics/grade_sheets.go`, `openapi/openapi.yaml` |

---

## 2. Remaining Real Differences (Architecture & Runtime)

| Area | Target (`pa/` & `design/architecture/`) | Actual (`src/` & `compose.yaml`) | Notes |
| :--- | :--- | :--- | :--- |
| **API Gateway** | **Nginx (`nginx:alpine`)** on ports `80/443` (`portal67-edge`), serving static Svelte bundle, TLS termination, edge rate limiting. | **Go Gateway** (`cmd/gateway`, port `8080`) + separate **SvelteKit Node SSR** container (`:3000`). Supports CORS allowlist and `X-Request-ID`, no TLS `443`. | Intentional prototype-v2 runtime choice. |
| **Services & Ports** | 5 HTTP services (`8081`–`8085`) + CLI `notification-worker`. | **6 HTTP services** (`identity:8081`, `academic:8082`, `affairs:8083`, `notification:8084`, `registration:8085`, `grades:8086`) + `gateway:8080`. | `auth-service` renamed to `identity-service`; `notification-worker` exposed as an HTTP service. |
| **PostgreSQL Version & Schemas** | PostgreSQL **16** Alpine, **4 schemas** (`auth`, `academic`, `registration`, `affairs`), **`UUID`** PKs. | PostgreSQL **18** Alpine (`uuidv7()`), **8 schemas** (`identity`, `academic`, `grades`, `registration`, `affairs`, `notification`, `portal67_events`, `portal67_security`), **`BIGINT`** PKs on domain tables. | Documented accurately in `diagrams/portal67-system-*.html`. |
| **Event Streams** | Single shared stream `portal67:events` (`ADR-007`). | Per-service streams under prefix `p67:v2` (`<prefix>:ev:<stream>`). | `internal/platform/events/redisbroker/`. |
| **Bulkhead CPU Limits (`NFR-15`)** | Dedicated resource caps for `registration-service`. | Not configured in `compose.yaml` (`deploy.resources.limits`). | Low-risk gap for local demo; note in PA5 if needed. |

---

## 3. Remaining Test & CI Follow-Ups

| Item | Current State | Action Needed |
| :--- | :--- | :--- |
| **`.github/workflows/perf.yml`** | Still polls `http://127.0.0.1:3000/sign-in` (route was renamed to `/login`). | Update `/sign-in` → `/login` to match `e2e.yml`. |
| **`.github/workflows/e2e.yml`** | Guards Playwright step behind `src/frontend/package.json` script `test:browser`; currently skips when absent. | Add `test:browser` script and Playwright E2E suite. |
| **Backend unit coverage outside core gate** | CI `>= 70%` gate covers `auth`, `academics`, `documents`, `gateway`, `service` (`37` `*_test.go` files total). | Expand unit tests for auxiliary packages (`tuition`, `notification`, `projections`, `platform/*`, `httpx`, `config`) if required by PA5. |

---

## 4. Recommended Path

Because the **domain rules, security parameters, DB tables, and frontend routes (`UI-01`–`UI-18`) now largely match**, the simplest path is to:
1. Keep the current Go Gateway + 6-service + PostgreSQL 18 + RS256 JWT architecture (already accurately reflected in `diagrams/`).
2. Fix the `/sign-in` → `/login` URL in `.github/workflows/perf.yml` and wire up `test:browser` for Playwright in `e2e.yml`.
3. Update PA3/PA4/PA5 narrative footnotes only where ports, schema names (`identity.*`), or `UUID` vs. `BIGINT` PKs are cited.
