# Backend Gap Analysis (`src/backend` vs. `pa/` & `docs-preview/`)

> **Back to:** [Documentation Hub (`README.md`)](README.md)  
> **Purpose:** Point-in-time audit summarizing deviations and missing features in the live `src/backend/` implementation (plus `compose.yaml`) when compared against the `pa/` deliverables (`T02-PA0.pdf`–`T02-PA4.pdf`) and the consolidated architecture specs in `design/architecture/`.

> **Note on placement:** This audit lives at the documentation root (`backend-gap-analysis.md`) rather than inside `design/architecture/` because it tracks current implementation drift against the target design, not the target architecture itself.

---

## Executive Summary

| Area | `pa/` (PA2–PA4) & `design/architecture/` | Live `src/backend/` + `compose.yaml` | Deviation Level |
| :--- | :--- | :--- | :--- |
| **Gateway Architecture** | Nginx (`nginx:alpine`, ports `80/443`, `portal67-edge`) | Go reverse proxy (`cmd/gateway`, port `8080`) + Node SSR frontend (`3000`) | **High** |
| **Microservices** | 5 HTTP services (`8081`–`8085`) + 1 CLI daemon (`notification-worker`) | 6 HTTP services (`8081`–`8086`) + `gateway` (`8080`) | **High** |
| **Authentication** | Stateless JWT (`Access <= 15m`, `Refresh <= 7d`), login via `MSSV`/`MSCB`, OAuth/SSO, Demo Switcher | **RS256 JWT** (`identity-service` signs, `gateway` verifies + Redis deny-list); login via `email`; OAuth/SSO & Demo Switcher still missing | **Partial** |
| **Database** | PostgreSQL 16, **46 BCNF tables** across 4 schemas (`auth`, `academic`, `registration`, `affairs`), `UUID` PKs | PostgreSQL 18 (uses `uuidv7()`), ~19 base tables in `public` + projections/outbox/inbox across **8 schemas** (6 service + 2 shared), `BIGINT` PKs *(plus post-PA3 `identity.personal_profiles`)* | **High** |
| **Registration Engine** | Redis Lua (`seat_reserve.lua`) → `202 Accepted` + polling `operations/{id}` + write-behind | Synchronous PostgreSQL transaction (`lockUser` → `lockSection` → `insertEnrollment`) | **High** |
| **Schedule Conflicts** | Non-blocking warning (`CONFLICT_DETECTED`, `BR-03` / `ADR-004`) | Hard-blocked (`ScheduleConflictError`) | **Business Rule** |
| **Docs Consistency** | `pa/` and `design/architecture/` share the same target baseline | Separate implementation branch lineage (`prototype-v2`) | **Docs aligned** |

---

## 1. Deviations / Mismatches

### 1.1. Infrastructure, Gateway & Microservices

| Item | Target (`pa/` & `design/architecture/`) | Actual (`src/backend/` & `compose.yaml`) | Notes / References |
| :--- | :--- | :--- | :--- |
| **API Gateway** | **Nginx (`nginx:alpine`)** on ports `80/443` (`portal67-edge`), serving static Svelte bundle, TLS termination, rate limiting, `X-Request-ID`. | **Go Gateway** (`cmd/gateway/main.go`, `internal/gateway/gateway.go`) on port `8080`; `frontend` runs as a separate Node SSR container on `3000`. Supports CORS allowlist (`CORS_ALLOWED_ORIGINS`), no TLS `443`, no gateway-level rate limit (login rate limiting lives inside `identity-service`). | Missing Nginx, TLS termination, and edge rate limiting. |
| **Services & Ports** | • `auth-service` (`8081`)<br>• `academic-service` (`8082`)<br>• `registration-service` (`8083`)<br>• `grades-service` (`8084`)<br>• `affairs-service` (`8085`)<br>• `notification-worker` (CLI daemon) | • `identity-service` (`8081`)<br>• `academic-service` (`8082`)<br>• `affairs-service` (`8083`)<br>• `notification-service` (`8084` — HTTP API)<br>• `registration-service` (`8085`)<br>• `grades-service` (`8086`) | `auth-service` renamed to `identity-service`; ports for `affairs`/`registration`/`grades` differ; `notification-worker` is an HTTP service. |
| **PostgreSQL Version** | PostgreSQL **16** Alpine | PostgreSQL **18** Alpine (`postgres:18-alpine`) — required because `00002_domain_events.sql` uses PG18's `uuidv7()` | `compose.yaml`, `db/services/00002_domain_events.sql` |

### 1.2. Authentication, Session & RBAC

| Item | Target (`pa/` & `design/architecture/`) | Actual (`src/backend/`) | Notes / References |
| :--- | :--- | :--- | :--- |
| **Auth Mechanism** | **Stateless JWT** (`RS256`/`HS256`, Access `<= 15m`, Refresh `<= 7d`, claims `sub`, `role`, `program_track`, `cohort`). | **RS256 JWT** signed exclusively by `identity-service` (`signing_keys` volume); `gateway` verifies public keys (`verification_keys` volume) and checks Redis deny-list. *(Aligned with `ADR-003`.)* | `src/backend/compose.yaml`, `internal/gateway/gateway.go`, `internal/platform/authn`. |
| **Login Identifier** | Institutional ID **`MSSV` / `MSCB`** (`auth.accounts.identifier`). | **`email`** (although `users` also has `institutional_id`). | `internal/auth/service.go` |
| **Argon2id Parameters** | `64 MB`, `3 iterations`, `2 threads` (`NFR-05`, `ADR-003`). | `19 MiB`, `2 iterations`, `1 thread` (`hashParams`). | `internal/auth/password.go` |
| **RBAC Roles** | 5 DB roles: `STUDENT`, `LECTURER`, `ACADEMIC_STAFF`, `AFFAIRS_STAFF`, `SYSTEM_ADMIN`; section roles: `PRIMARY`, `CO_LECTURER`, `TA`. | 3 DB roles: `student`, `lecturer`, `staff`; single `lecturer_id` per `section`. | `db/migrations/00001_auth.sql`, `00002_academics.sql` |

### 1.3. Database, Registration Engine & API Contracts

| Item | Target (`pa/` & `design/architecture/`) | Actual (`src/backend/`) | Notes / References |
| :--- | :--- | :--- | :--- |
| **Schema & PKs** | **46 BCNF tables** across 4 schemas (`auth`, `academic`, `registration`, `affairs`), **`UUID`** PKs. | ~19 base tables in `public` (`db/migrations/`) + projections/outbox/inbox across **8 schemas** (`identity`, `academic`, `grades`, `registration`, `affairs`, `notification`, `portal67_events`, `portal67_security`), **`BIGINT IDENTITY`** PKs. | Not yet split into `faculties`, `departments`, `programs`, `students`, `lecturers`, `classrooms`, `section_schedules`. |
| **Event Streams** | Single shared stream `portal67:events` (`ADR-007`). | Per-service streams under prefix `p67:v2` (`<prefix>:ev:<stream>`). | `internal/platform/events/redisbroker/` |
| **Seat Reservation Engine** | **Redis Lua** (`seat_reserve.lua` / `seat_release.lua`) `<= 10ms` → **`202 Accepted` + `operationId`** → poll `GET /api/registration/operations/{id}` → write-behind via Redis Streams. | **Synchronous PostgreSQL transaction** (`lockUser` → `lockSection` → `countActive` → `insertEnrollment` + write `outbox`), returning the outcome directly. | `ADR-007`, `NFR-02` vs. `internal/academics/service.go`. |
| **Timetable Conflicts** | **Non-blocking warning**: return `CONFLICT_DETECTED` and still allow registration (`BR-03`, `ADR-004`). | **Hard block**: return `ScheduleConflictError` and reject registration. | `internal/academics/service.go` (`Register`) |
| **Grade Precision** | `NUMERIC(3,1)` (`0.0`–`10.0`, max **1 decimal place**, `BR-09`, `TC-19` rejects `8.25`). | `NUMERIC(4,2)` (allows 2 decimal places). | `db/migrations/00002_academics.sql` |
| **Request Types & States** | **14 request types** (`request_types`), 6 states (`SUBMITTED`, `UNDER_REVIEW`, `REQUIRES_INFORMATION`, `APPROVED`, `REJECTED`, `COMPLETED`), student clarification via `PUT /api/affairs/requests/{id}`. | **3 base types** (`enrollment_confirmation`, `transcript`, `other`), 3 states (`pending`, `approved`, `rejected`); request templates endpoint now returns typed `required_evidence` (`attachment`, `fields`). | `internal/documents/service.go`, `openapi/openapi.yaml` |
| **API Paths, Status Codes & Errors** | • Prefixes: `/api/auth/*`, `/api/academic/*`, `/api/registration/*`, `/api/grades/*`, `/api/affairs/*`<br>• Register: `POST /api/registration/sections/register` (`202`), drop `DELETE /api/registration/sections/{id}` (`202`/`200`), outside window `403`<br>• Health: `/health`<br>• Error: `{"code":"...","message":"..."}` | • Uses service prefixes (`/api/academic/terms`, `/api/registration/enrollments`, `/api/grades/me/results`, `/api/affairs/document-requests`, `/api/notifications/mine`) with different resource names<br>• Register: `POST /api/registration/enrollments` (`201`), drop `DELETE /api/registration/enrollments/{id}` (`200`), outside window `409`<br>• Health: `/api/health`, `/api/ready`<br>• Error: `{"error":"<text>"}` (no machine-readable code; conflict errors include `"conflicts"`) | `internal/routing/routes.go`, `internal/academics/handler.go`, `openapi/openapi.yaml` |

---

## 2. Missing Features & Recent Progress in `src/backend/`

### 2.1. Implemented Recently (PR #22 / #33 — `main@da8c0be`)
- [x] **Owner-only personal profile:** Added `personal_profiles` table (`00039_personal_profiles.sql`, `db/services/00038_personal_profiles.sql`) and `GET`/`PUT /api/auth/me/profile` with optimistic concurrency (`version`, `409 Conflict` on stale write) and `Cache-Control: no-store`.
- [x] **Enriched `GradeSheet` & appeal deadline:** `GradeSheet` now includes `students` (review roster), `bands` (semester conversion bands), and `return_reason`; grade items include `appeal_closes_at`.
- [x] **Typed request templates:** OpenAPI response schema now defines `code`, `name`, `category`, and `required_evidence` (`attachment`, `fields`).

### 2.2. Still Missing — Auth, Profile & Dashboard
- [ ] **OAuth 2.0 / OIDC SSO callback** (`GET /api/auth/oauth/callback`, `oauth_identities`, `FR-01`).
- [ ] **Demo Persona Switcher** (`POST /api/auth/demo-login`, `FR-02`).
- [ ] **Academic Profile & Dashboard Aggregation** (`FR-04`, `FR-05`): still missing `program`, `cohort_year`, `academic_status`, `advisor_id`. (`auth.Store.updateUser` exists in `internal/auth/store.go` but has no route yet.)

### 2.3. Still Missing — Academic Catalog & Multi-Track Model
- [ ] **Standard vs. Project-based track separation (`ADR-008`, `BR-06`):** Missing `faculties`, `departments`, `program_types` (`STANDARD` 2 terms/yr vs. `PROJECT_BASED` 3 terms/yr), `programs`, `course_prerequisites`.
- [ ] **Theory–Practice encapsulation (`BR-07`, `ADR-008`):** Missing `has_lab` on `courses`, `THEORY`/`PRACTICE` session split, and `classrooms` with `CS1_NV_CU` / `CS2_LINH_TRUNG`.
- [ ] **Staff catalog CRUD (`FR-26`):** Missing full CRUD for `programs`, `terms`, `courses`, `sections`, `classrooms`, `exam_schedules`, `section_lecturers`, and `exam_proctors`.

### 2.4. Still Missing — Registration & Planning
- [ ] **Registration windows (`FR-25`, `BR-01`):** Missing track/cohort-scoped `registration_windows` and separate `drop_deadline`.
- [ ] **Draft Schedule Planner (`FR-10`, `BR-05`):** Missing `planner_drafts`, `planner_items`, and `POST /api/registration/planner/save`.
- [ ] **Cross-enrollment petition (`FR-12`, `BR-06`):** Missing `is_cross_enrollment_allowed` flag and formal petition workflow.
- [ ] **Specialization preferences (`FR-11` / `UC-24`):** Deferred in both UI and backend.

### 2.5. Still Missing — Grades, Rubrics & Appeals
- [ ] **Dynamic component rubrics (`FR-17`, `BR-10`):** Verify dynamic `grade_components` (weights summing to `100%`) and `student_grades` normalization versus single-score storage.
- [ ] **Four-Eyes workflow completeness (`FR-18`, `FR-19`, `BR-12`, `BR-14`):** Ensure `PRIMARY`-only submission and full `DRAFT → SUBMITTED → FINALIZED` + return separation of duties.
- [ ] **Post-finalization corrections (`FR-20`, `BR-13`):** Immutable finalized scores with `grade_correction_logs` requiring `requested_by != approved_by`.
- [ ] **Grade appeals (`FR-24`, `BR-17`):** `appeal_windows` and `grade_appeals` end-to-end backend tables/routes.
- [ ] **Retake GPA policy (`BR-11`):** Cumulative GPA must count only the highest score for retaken courses.

### 2.6. Still Missing — Affairs, Notifications & NFRs
- [ ] **11/14 administrative request types** still missing.
- [ ] **Attachments & revision cycle (`FR-21`, `BR-15`, `BR-16`):** Missing `request_attachments`, `request_revisions`, `tracking_code`, optimistic locking `version`, and `affairs_uploads` volume.
- [ ] **Targeted announcements (`FR-29`):** Missing `announcements` (Markdown, `GLOBAL` / `PROGRAM` / `FACULTY`).
- [ ] **Notification read state (`FR-28`):** `notification.notifications` (`db/services/00003_notifications.sql`) lacks `read_at` and `PATCH .../read`.
- [ ] **Bulkhead CPU isolation (`NFR-15`):** `compose.yaml` lacks `deploy.resources.limits` for `registration-service`.
- [ ] **Load testing & coverage (`NFR-01`–`NFR-04`, `NFR-13`):** `tests/k6/` (`load-latency.js`, `registration-race.js`, `fault-isolation.js`) and CI `>= 70%` gate exist in `.github/workflows/backend.yml` (core packages: `auth`, `academics`, `documents`, `gateway`, `service`). However, `NFR-02`/`NFR-03` target the unimplemented Redis seat engine, and `tuition`, `notification`, `projections`, `platform/*`, `httpx`, and `config` still lack `*_test.go` files.

---

## 3. Internal Contradictions Across `pa/` Documents

Before aligning code to docs (or docs to code), resolve these internal discrepancies between `PA2`/`PA3` and `PA4`:

| Topic | `PA2` / `PA3` | `PA4` | Current Code |
| :--- | :--- | :--- | :--- |
| **Schedule conflict on register** | Non-blocking warning (`CONFLICT_DETECTED`, `BR-03`, `ADR-004`, `TC-16`) | `DT-1 R7`: `409 Conflict` | `409` + `conflicts` list |
| **Grade precision** | `BR-09`, `TC-19`: max **1 decimal place** | `§3.1`: **2 decimal places** | `NUMERIC(4,2)` |
| **Day-of-week numbering** | PA3 (`section_schedules`): `2–8` | `§3.1`: `1–7` | `1–7` |
| **Register outside window** | `AC-F03-04`, `TC-12`: `403 Forbidden` | `DT-1 R3`: `409 Conflict` | `409` |
| **Reading another student's request** | `TC-06`: `403 Forbidden` | `DT-7 R2`: `404 Not Found` | `404` |
| **Drop course HTTP status** | PA3 / `TC-09`: `202 Accepted` | Some sections say `200 OK` | `200 OK` |

---

## 4. Alignment with `docs-preview/` & Recommended Path

1. **`design/architecture/` matches `pa/` closely:** The 3 consolidated architecture specs describe the same target design (5 Go services + `notification-worker`, Nginx gateway, 46 tables across 4 schemas, JWT + Argon2id `64MB/3/2`, Redis Lua + Streams, 14 request types, Four-Eyes gradebook, `STANDARD` vs. `PROJECT_BASED`).
2. **Minor doc differences:** `design/architecture/` documents `ADR-005` and `ADR-006` in full (whereas `T02-PA3.pdf` §3.6 lists only `ADR-001`–`004`, `007`–`008`), locks the count at **46 physical tables**, and explicitly marks `FR-11` (`UC-24`) as deferred in the UI.
3. **Recommended decision for the team:**
   - **Option A — Align code to target docs:** Implement the missing business features, switch conflicts to non-blocking, finish rubrics/Four-Eyes/14 request types/announcements, and decide whether to adopt Nginx + Redis Lua + JWT.
   - **Option B — Align target docs to current code:** If keeping the Go Gateway + RS256 JWT + outbox/inbox architecture for the demo, update `PA3`/`PA4`/`design/architecture/` to reflect the actual architecture while still closing the missing functional items in Section 2.
