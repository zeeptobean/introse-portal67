# Testing (`test/`) — Status & Test Plan

> Back to [Documentation Hub (`README.md`)](../README.md)

This directory tracks **what is already tested** (automated CI gates and manual/browser checks) and **what is planned to be tested** next for Portal67.

---

## 1. Existing Verification Reports

| File | Scope | Status |
| :--- | :--- | :--- |
| [student-academics.md](student-academics.md) | Student Schedule, Exams, and Grades pages (20 Dec 2026) — unit tests, `pnpm check`/`build`, and Edge responsive checks (mocked API). | Completed (mocked API) |

---

## 2. Automated Test Suites & CI Gates (Currently Configured)

| Layer | Workflow / Location | Coverage & Gates |
| :--- | :--- | :--- |
| **Backend (Go)** | [`.github/workflows/backend.yml`](../../.github/workflows/backend.yml)<br>**37** `*_test.go` files in `src/backend/` | Runs against PostgreSQL 18 + Redis 7.2 with `-race`, `go vet`, and Docker Compose validation. Enforces **`>= 70%`** statement coverage (`NFR-13`) on core packages (`auth`, `academics`, `documents`, `gateway`, `service`). |
| **Frontend (SvelteKit)** | [`.github/workflows/frontend.yml`](../../.github/workflows/frontend.yml)<br>**15** `*.test.ts` files in `src/frontend/src/` | Runs `pnpm lint`, `pnpm check`, `pnpm test`, `pnpm build`, and enforces **`<= 450 KiB`** gzipped JS+CSS bundle (`NFR-09`). |
| **Stack Smoke & E2E** | [`.github/workflows/e2e.yml`](../../.github/workflows/e2e.yml) | Boots full Docker Compose stack, asserts ready within **`<= 60s`** (`NFR-14`), samples service health every 10s (`NFR-12`). Playwright step runs when `test:browser` is configured in `src/frontend/package.json` (currently skipped if absent). |
| **Performance & Load** | [`.github/workflows/perf.yml`](../../.github/workflows/perf.yml)<br>`tests/k6/` | Weekly / manual dispatch: `load-latency.js`, `registration-race.js`, `fault-isolation.js`, `TestSeatThroughput`, and Lighthouse CI. |

### Frontend Test Files (`src/frontend/src/`)
- **Shared:** `lib/academics/calendar.test.ts`, `lib/academics/data.test.ts`, `lib/api/client.test.ts`
- **Student:** `dashboard/today.test.ts`, `schedule/schedule.test.ts`, `exams/exams.test.ts`, `grades/grades.test.ts`, `grades/summary.test.ts`, `register/enrollment.test.ts`, `register/petitions.test.ts`, `requests/forms.test.ts`
- **Lecturer & Staff:** `lecturer/submission.test.ts`, `grades/manage/grades-manager.test.ts`, `(staff)/staff.test.ts`, `(staff)/work/queue.test.ts`

---

## 3. Planned / Pending Tests

### Integration & End-to-End
- [ ] **Configure Playwright `test:browser` script** in `src/frontend/package.json` so `.github/workflows/e2e.yml` executes real browser E2E flows instead of skipping.
- [ ] **Live-stack smoke test for PR #22 & #33 features:** Verify `GET`/`PUT /api/auth/me/profile` (`409 Conflict` on stale `version`, `Cache-Control: no-store`), `GradeSheet` review with `students` + `bands` + `return_reason`, appeal window deadline (`appeal_closes_at`), typed request templates, and Penpot v2 dialogs/drawers against seeded PostgreSQL + Redis.
- [ ] **Cross-role RBAC & negative security checks:** Verify student/lecturer/staff isolation on live API routes (401/403/404).

### Unit Coverage Gaps
- [ ] Add `*_test.go` coverage for backend packages outside the core CI gate (`tuition`, `notification`, `projections`, `platform/*`, `httpx`, `config`).
- [ ] Add frontend unit/component tests for `profile/Personal.svelte`, `lib/Panel.svelte`, `lib/Toast.svelte`, and `requests/RequestDetail.svelte`.

### Performance, Accessibility & Usability
- [ ] Fix `.github/workflows/perf.yml` readiness/Lighthouse URL (`/sign-in` → `/login` to match the current route and `e2e.yml`).
- [ ] Execute and record `tests/k6/` + Lighthouse results for PA5 (`NFR-01`–`NFR-04`, `NFR-12`).
- [ ] Complete keyboard-only navigation, 320px/200% zoom reflow, WCAG 2.2 AA contrast checks, and formative usability sessions (`portal67-design-validation.md` §3–§4).

### Official Deliverables
- [ ] Add `PA4_Section_4_Test_Cases.md` and `T02-PA4.docx` once merged from the PA4 branch.
