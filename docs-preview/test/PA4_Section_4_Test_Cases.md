# 4 Test Cases

> **Project:** Portal67 — Unified Academic & Administrative Web Portal  
> **Document:** PA4 — Test Plan & Test Cases (Section 4: Test Cases)  
> **Baseline Sources:** `T02-PA4.docx` (Sections 1–3, 5), `T02-PA2.pdf`, `T02-PA3.pdf`, and `src/backend/`  
> **Scope Note:** All test cases below are synchronized with **PA2 requirements (`FR-01`–`FR-29`, `BR-01`–`BR-20`, `NFR-01`–`NFR-15`)**, **PA3 architecture & UI specifications (`UI-01`–`UI-18`, 5 Go microservices + `notification-worker`, 46 PostgreSQL tables)**, and **PA4 Test Design (`DT-1`–`DT-7`, §3.1)**. `Automated?` follows the PA4 automation plan (see note below).

---

## 4.1 List of Test Cases

*[Title format: Action + Function + Condition (e.g., "Verify registration fails when the course is full"). Every boundary value in Section 3.1 and every decision-table rule in Section 3.2 (DT-1 to DT-7) is mapped to at least one test case, covering all Must-have requirements from PA2.]*

| ID | Title | Req. / use case | Technique | Priority | Automated? |
| :--- | :--- | :--- | :--- | :---: | :---: |
| **TC-01** | Verify sign-in succeeds when valid institutional credentials (`MSSV`/`MSCB`) and active account are provided (DT-5 R5; Student/Lecturer/Staff) | FR-01 / UC-01 | EP / DT-5 | High | Yes |
| **TC-02** | Verify sign-in normalizes institutional identifier / email case and outer whitespace when entered | FR-01 / UC-01 | EP | Medium | Yes |
| **TC-03** | Verify sign-in is rate-limited when attempts exceed 5 per identifier or 30 per IP within 15 minutes (DT-5 R1) | FR-01 / UC-01 | BVA / DT-5 | High | Yes |
| **TC-04** | Verify sign-in returns identical 401 message when identifier is unknown or password is wrong (DT-5 R2, R3) | FR-01 / UC-01 | DT-5 | High | Yes |
| **TC-05** | Verify sign-in fails with 403 when user account is inactive (DT-5 R4) | FR-01 / UC-01 | DT-5 | High | Yes |
| **TC-06** | Verify access control enforces role and ownership across student, lecturer, staff, and unauthenticated requests (DT-7 R1–R10) | FR-03, NFR-07 / UC-01 | Security / DT-7 | High | Yes |
| **TC-07** | Verify student dashboard aggregates daily schedule, GPA, earned credits, pending requests, and announcements when loaded | FR-04 / UC-13 | Use Case | High | No |
| **TC-08** | Verify section catalog search and filtering display eligible offerings and meeting details when term is selected | FR-06 / UC-02 | Use Case | High | Yes |
| **TC-09** | Verify section registration succeeds when seat is free, window is open, and no conflict exists (DT-1 R8; integrated Theory + Practice) | FR-07, BR-07 / UC-03 | Use Case / DT-1 | High | Yes |
| **TC-10** | Verify section registration fails with 403 when caller is non-student or inactive student (DT-1 R1) | FR-07, FR-03 / UC-03 | DT-1 | High | Yes |
| **TC-11** | Verify section registration fails with 404 when target section does not exist (DT-1 R2) | FR-07 / UC-03 | DT-1 | Medium | Yes |
| **TC-12** | Verify registration and drop fail at window and drop_deadline boundaries before opening and at/after closing (DT-1 R3, DT-2 R2) | FR-07, FR-08, BR-01 / UC-03, UC-04 | BVA / DT-1, DT-2 | High | Yes |
| **TC-13** | Verify section registration fails with 409 when student is already enrolled in the same section or course (DT-1 R4, R5) | FR-07, BR-02 / UC-03 | DT-1 | High | Yes |
| **TC-14** | Verify section registration fails with 409 when section capacity is full (DT-1 R6; 39/40 vs 40/40 and 0/1 vs 1/1) | FR-07, BR-04 / UC-03 | BVA / DT-1 | High | Yes |
| **TC-15** | Verify concurrent registration prevents over-allocation when 1 or 0 seats remain under 1, 2 and 50 simultaneous requests | FR-07, NFR-04 / UC-03 | Concurrency / BVA | High | Yes |
| **TC-16** | Verify section registration detects timetable overlap and displays non-blocking `CONFLICT_DETECTED` amber advisory while permitting submission (BR-03, ADR-004; 09:09 vs 09:10) | FR-09, BR-03 / UC-03 | BVA / DT-1 | High | Yes |
| **TC-17** | Verify enrollment drop releases seat after relational commit and rejects unauthorized, already-dropped, or graded drops (DT-2 R1, R3, R4, R5) | FR-08, BR-08 / UC-04 | State Transition / DT-2 | High | Yes |
| **TC-18** | Verify weekly timetable displays enrolled Theory and Practice meetings and marks overlapping sessions | FR-13, BR-07 / UC-05 | Use Case | High | Yes |
| **TC-19** | Verify grade entry validation rejects invalid scores (>1 decimal or out of 0.0–10.0) and batches while accepting boundary values 0.0 and 10.0 (DT-3 R2) | FR-17, BR-09 / UC-08 | BVA / EP / DT-3 | High | Yes |
| **TC-20** | Verify grade save fails with 403/404/409/400 when role, section, assignment, sheet status, or active enrollment rules fail (DT-3 R1, R3–R6) | FR-17, FR-03, BR-12, BR-13, BR-14 / UC-08 | Security / DT-3 | High | Yes |
| **TC-21** | Verify lecturer Draft grade save succeeds for valid 1-decimal scores and avoids duplicate audit history (DT-3 R7) | FR-17, BR-09 / UC-08 | Use Case / DT-3 | High | Yes |
| **TC-22** | Verify letter-grade conversion and GPA calculation handle boundary scores, rounding, retaken courses, and zero graded credits | FR-15, BR-11 / UC-09 | BVA / EP | High | Yes |
| **TC-23** | Verify primary lecturer submits completed Draft grade sheet (100% rubric weights, no missing scores) and restricts TA submission | FR-18, BR-10, BR-12, BR-14 / UC-14 | State Transition / BVA | High | No |
| **TC-24** | Verify Academic Affairs finalizes Submitted grade sheet (updating official GPA/credits) or returns it to Draft for correction with mandatory comment | FR-15, FR-19, BR-11, BR-12 / UC-09, UC-15 | State Transition | High | No |
| **TC-25** | Verify document request submission validates request type and purpose length boundaries (0, 1, 1000, 1001 Unicode chars) | FR-21 / UC-10 | BVA / EP | Medium | Yes |
| **TC-26** | Verify student tracks submitted document request status and history in My Requests | FR-23 / UC-10 | Use Case | High | Yes |
| **TC-27** | Verify staff decision approves or rejects pending request and rejects unauthorized, invalid, missing, or concurrent stale-version requests (DT-4 R1–R6) | FR-22, FR-23, BR-15 / UC-11 | State Transition / DT-4 | High | Yes |
| **TC-28** | Verify term registration window setup rejects invalid `opens_at`, `drop_deadline`, and `closes_at` boundary dates | FR-25 / UC-16 | BVA | High | No |
| **TC-29** | Verify course and section setup validates credits, capacity, weekday (`2`–`8`), meeting times, and capacity reduction below active count | FR-26 / UC-12 | BVA | High | No |
| **TC-30** | Verify tuition charge and payment validation reject out-of-range VND amounts, future dates (> +60s), invalid description lengths (>200 chars), and check 5 balance statuses | FR-27 / UC-06, UC-07 | BVA / EP | Medium | Yes |
| **TC-31** | Verify staff payment voiding and replacement (`replaces_payment_id`) handle role, missing fields, voided payment, and 5 term balance statuses (DT-6 R1–R7) | FR-27 / UC-07 | State Transition / DT-6 | Medium | Yes |
| **TC-32** | Verify lifecycle events dispatch asynchronous in-app notifications via Redis Streams consumer | FR-28 / UC-18 | Integration / Use Case | High | No |
| **TC-33** | Verify staff announcement broadcast publishes markdown announcement to intended audience dashboards | FR-29 / UC-17 | Use Case | High | No |
| **TC-34** | Verify portal UI renders without horizontal overflow across 375px, 768px, and 1280px+ viewports and meets WCAG 2.1 AA | NFR-08, NFR-10 | BVA / Visual | Medium | Yes |
| **TC-35** | Verify enrollment persistence rolls back cleanly on outbox failure and retries relay delivery without partial or duplicate records | NFR-11 | Error Guessing / Integration | High | Yes |
| **TC-36** | Verify read and concurrent registration endpoints meet p95 latency and throughput targets under k6 load | NFR-01, NFR-02, NFR-03 | Performance | Medium | Yes |
| **TC-37** | Verify flash-crowd registration CPU saturation causes 0% cascade failure on grade and affairs endpoints | NFR-15 | Fault Isolation | Medium | Yes |
| **TC-38** | Verify stored user passwords are hashed using Argon2id (64 MB, 3 iterations, 2 threads) | NFR-05 | Security | High | No |
| **TC-39** | Verify clean Docker Compose multi-service startup reaches healthy operational state within 60s | NFR-14 | Portability | High | No |
| **TC-40** | Verify sign-in succeeds via institutional OAuth/SSO callback for pre-provisioned account and rejects unprovisioned identity | FR-01, BR-20 / UC-01 | Use Case | High | Yes |
| **TC-41** | Verify registration rejects Standard student enrolling in Project-based section with 403 Forbidden (BR-06, ADR-008) | FR-06, FR-07, BR-06 / UC-03 | EP / Security | High | Yes |
| **TC-42** | Verify administrative request clarification (`REQUIRES_INFORMATION -> SUBMITTED`) preserves history and approved fulfillment transitions to `COMPLETED` | FR-22, FR-23, BR-15, BR-16 / UC-10, UC-11 | State Transition | High | No |
| **TC-43** | Verify JWT Access Token is rejected (401) after 901s (> 15 min) and Refresh Token expires after > 7 days | NFR-06 | BVA / Security | High | Yes |
| **TC-44** | Verify production frontend gzipped JS+CSS bundle is <= 450 KB and Lighthouse 4G FCP is <= 1.5s | NFR-09 | Performance | Medium | Yes |
| **TC-45** | Verify `/health` endpoint on all 5 Go microservices returns HTTP 200 in <= 50 ms | NFR-12 | Observability | Medium | Yes |

> **Note on prototype coverage gaps (aligned with T02-PA4 §2.1 "Objectives and Scope"):** In the current `src/backend/` prototype, grade-sheet submission/finalization (`TC-23`, `TC-24`), admin term/section CRUD (`TC-28`, `TC-29`), notification fan-out (`TC-32`), and announcements (`TC-33`) are not yet implemented, and the frontend (`src/frontend/`) is temporary/incomplete. All missing Must-have features and unimplemented UI screens are tracked as coverage gaps in PA4/PA5.
>
> **Automated? column meaning (PA4 Automation Plan):**
> - **`Yes`** indicates test cases that are automatable using the team's testing stack (`go test` unit/integration tests, REST/API integration scripts, k6 load/fault-isolation scripts, and Playwright + Axe-core/Lighthouse for responsive/accessibility checks). Among these, **`TC-09`, `TC-12`, `TC-15`, `TC-17`, and `TC-35`** already have committed Go tests in `src/backend/internal/academics/` (`service_test.go`, `registration_integration_test.go` — reflecting the early modular prototype prior to the 5-microservice separation defined in PA3), while the remaining `Yes` cases will be automated as part of the PA5 test suite. Note that manual screen-reader checks (NVDA/ChromeVox) under `TC-34` remain manual alongside automated Axe-core/Lighthouse runs.
> - **`No`** indicates test cases that are not yet automatable at PA4 time for two reasons:
>   1. **Unimplemented prototype gaps (8 cases):** `TC-07` (dashboard lacks GPA, pending-request, and announcement aggregation), `TC-23` & `TC-24` (grade-sheet `DRAFT -> SUBMITTED -> FINALIZED` workflow, return-for-correction, and TA vs. Primary Lecturer lock not yet implemented in `src/backend/`), `TC-28` & `TC-29` (admin CRUD APIs/UIs for registration windows and courses/sections not yet implemented; currently seeded via SQL), `TC-32` & `TC-33` (asynchronous notification fan-out consumer and staff announcement broadcast not yet implemented), and `TC-42` (clarification revision cycle `REQUIRES_INFORMATION -> SUBMITTED` and `COMPLETED` transition). Without working endpoints/workflows, automated tests cannot be executed yet.
>   2. **Manual audit & environment timing (2 cases):** `TC-38` verifies Argon2id hashes via database/code audit (`NFR-05`) and `TC-39` verifies clean `docker compose up -d <= 60s` cold-start timing (`NFR-14`), which are normally run as manual CLI/ops checks for PA5 evidence.
>
>   **If any of these `No` cases are implemented and automated during PA5 execution, their status will be updated to `Yes` in PA5.**
>
> **PA2/PA3 Alignment Note:** This specification has been reconciled with PA2/PA3: (1) timetable overlaps (`TC-16`) emit a non-blocking `CONFLICT_DETECTED` amber advisory rather than rejecting with `409` (`FR-09`, `BR-03`, `ADR-004`); (2) grade scores (`TC-19`, `TC-21`) enforce 1 decimal place on the `0.0`–`10.0` scale (`BR-09`, `NUMERIC(3,1)`); and (3) API endpoints, JWT auth (`MSSV`/`MSCB`), and PostgreSQL table/status names follow the PA3 specification (`docs-preview/design/architecture/`).

---

## 4.2 Test Case Specifications

*[Specify the 15–20 most important test cases. Actual results are recorded in PA5.]*

### 4.2.1 Test Case TC-01

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-01 |
| **Title** | Verify sign-in succeeds when valid institutional credentials (`MSSV`/`MSCB`) and active account are provided (DT-5 R5; Student/Lecturer/Staff) |
| **Related requirement / use case** | FR-01 / UC-01 (DT-5 R5, AC-F01-01, ADR-003) |
| **Technique** | Equivalence Partitioning (EP) / Decision Table |
| **Priority** | High |
| **Pre-conditions** | 1. `auth.accounts`, `auth.passwords`, and `auth.account_roles` are seeded with active pre-provisioned accounts (`24127003`, `GV001`, `NV001`).<br>2. User is unauthenticated on `UI-01` (Sign in) and within rate limits. |
| **Test data** | - Student: `24127003` / `CorrectPassword123!`<br>- Lecturer: `GV001` / `CorrectPassword123!`<br>- Staff: `NV001` / `CorrectPassword123!` |
| **Test steps** | 1. Submit `POST /api/auth/login` (or sign in via `UI-01`) with institutional identifier and password.<br>2. Inspect HTTP response status and returned JWT tokens (`access_token`, `refresh_token`).<br>3. Call `GET /api/auth/me` with `Authorization: Bearer <access_token>`.<br>4. Verify redirection to the role's start screen (`UI-02` for student, `UI-10` for lecturer, `UI-12` for staff).<br>5. Repeat for each role. |
| **Expected result** | 1. Login returns HTTP `200 OK` with Access Token (`TTL <= 15 min`) and Refresh Token (`TTL <= 7 days`).<br>2. Access Token claims contain `sub`, `role`, and `student_id`/`staff_id` (plus `program_track`/`cohort` for students).<br>3. `GET /api/auth/me` returns the matching user and role; user lands on `UI-02`, `UI-10`, or `UI-12`. |
| **Post-conditions** | An active authenticated JWT session exists for the tested user role. |

---

### 4.2.2 Test Case TC-03

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-03 |
| **Title** | Verify sign-in is rate-limited when attempts exceed 5 per identifier or 30 per IP within 15 minutes (DT-5 R1) |
| **Related requirement / use case** | FR-01 / UC-01 (DT-5 R1) |
| **Technique** | BVA / DT-1 |
| **Priority** | High |
| **Pre-conditions** | 1. Auth rate limiter is configured with `loginAttemptsPerIdentifier = 5`, `loginAttemptsPerIP = 30`, `loginWindow = 15m`.<br>2. No prior failed attempts exist for the test identifier/IP. |
| **Test data** | Identifier: `24127003`<br>Wrong password: `WrongPassword!` (attempts 1–5), then valid password `CorrectPassword123!` (attempt 6); plus 31st attempt from same IP across distinct identifiers; and 1st attempt after 15-minute window reset. |
| **Test steps** | 1. Submit 5 failed `POST /api/auth/login` requests for `24127003`.<br>2. Submit a 6th request for `24127003` with the **correct** password.<br>3. From a single IP, submit 30 requests across different identifiers, then submit a 31st request.<br>4. Advance/wait past the 15-minute window and submit a login request with valid credentials. |
| **Expected result** | 1. Attempts 1–5 are processed (not rate-limited).<br>2. Attempt 6 for the same identifier and attempt 31 for the same IP are rejected with HTTP `429 Too Many Requests` (`Retry-After` set).<br>3. After the 15-minute window resets, sign-in succeeds with HTTP `200` and clears the identifier counter. |
| **Post-conditions** | Rate-limiter counters reset after window expiry or successful login. |

---

### 4.2.3 Test Case TC-04

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-04 |
| **Title** | Verify sign-in returns identical 401 message when identifier is unknown or password is wrong (DT-5 R2, R3) |
| **Related requirement / use case** | FR-01 / UC-01 (DT-5 R2, R3) |
| **Technique** | Decision Table (DT-5) |
| **Priority** | High |
| **Pre-conditions** | 1. `24127003` exists in `auth.accounts`.<br>2. `99999999` does not exist in `auth.accounts`. |
| **Test data** | - Unknown identifier (R2): `99999999` / `CorrectPassword123!`<br>- Wrong password (R3): `24127003` / `WrongPass123!` |
| **Test steps** | 1. Send `POST /api/auth/login` with `99999999` and `CorrectPassword123!`.<br>2. Send `POST /api/auth/login` with `24127003` and `WrongPass123!`.<br>3. Compare HTTP status codes and error messages. |
| **Expected result** | 1. Both requests return HTTP `401 Unauthorized`.<br>2. Both responses return the identical error message `"invalid identifier or password"` so account existence is not leaked.<br>3. No JWT tokens are issued. |
| **Post-conditions** | User remains unauthenticated. |

---

### 4.2.4 Test Case TC-06

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-06 |
| **Title** | Verify access control enforces role and ownership across student, lecturer, staff, and unauthenticated requests (DT-7 R1–R10) |
| **Related requirement / use case** | FR-03, NFR-07 / UC-01 (DT-7, AC-F01-02) |
| **Technique** | Security / Decision Table (DT-7) |
| **Priority** | High |
| **Pre-conditions** | 1. Seeded accounts exist for Student A (`24127003`), Student B (`24127008`), Lecturer (`GV001`, `GV002`), and Affairs/Academic Staff (`NV001`).<br>2. Student B owns a document request `<studentB_req>` and an active enrollment in section `<studentB_sec>`; section `CSC13002_01` is assigned to `GV001`. |
| **Test data** | - R10: unauthenticated `GET /api/grades/mine` -> `401`<br>- R1: Student A `GET /api/grades/mine` -> `200` with own rows only<br>- R2: Student A `GET /api/affairs/requests/<studentB_req>` -> `403`<br>- R3: Student A `DELETE /api/registration/sections/<studentB_sec>` -> `403`<br>- R4: Student A `GET /api/affairs/requests/queue` -> `403`<br>- R5: Student A `PUT /api/grades/sections/CSC13002_01` -> `403`<br>- R6: `GV001` `PUT /api/grades/sections/<GV002_section>` -> `403`<br>- R7: Lecturer `POST /api/registration/sections/register` -> `403`<br>- R8: Staff `GET /api/affairs/requests/queue` -> `200`<br>- R9: Staff `PUT /api/grades/sections/CSC13002_01` -> `403` |
| **Test steps** | 1. Send `GET /api/grades/mine` with no Bearer token and with an expired token (R10).<br>2. Sign in as Student A, read own grades (R1), then send `GET /api/affairs/requests/queue` (R4).<br>3. As Student A, request Student B's `<studentB_req>` (R2), attempt to drop Student B's `<studentB_sec>` (R3), and attempt `PUT /api/grades/sections/CSC13002_01` (R5).<br>4. Sign in as `GV001`, attempt a grade save on a section assigned to `GV002` (R6), then `POST /api/registration/sections/register` (R7).<br>5. Sign in as `NV001`, list the staff request queue (R8), then attempt `PUT /api/grades/sections/CSC13002_01` (R9). |
| **Expected result** | 1. Unauthenticated/expired requests return HTTP `401` (R10).<br>2. Own-data and staff queue requests return HTTP `200` with only authorized rows (R1, R8).<br>3. Cross-role and cross-student IDOR requests return HTTP `403 Forbidden` (`{"code": "FORBIDDEN", "message": "Insufficient permissions"}`) with 0 private data leaks and leave Student B's records unchanged (R2–R7, R9). |
| **Post-conditions** | No unauthorized data is exposed or mutated. |

---

### 4.2.5 Test Case TC-09

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-09 |
| **Title** | Verify section registration succeeds when seat is free, window is open, and no conflict exists (DT-1 R8; integrated Theory + Practice) |
| **Related requirement / use case** | FR-07, BR-07 / UC-03 (DT-1 R8, AC-F03-01) |
| **Technique** | Use Case / DT-1 |
| **Priority** | High |
| **Pre-conditions** | 1. Student `24127003` (`STANDARD` track) is signed in.<br>2. Term `2026-1` registration window for `STANDARD` is `OPEN` in `registration.registration_windows`.<br>3. Lab course `CSC10002_01` (`has_lab = TRUE`, capacity 40, 38/40 enrolled) and specialized topic `CSC15001_01` (capacity 25, 20/25 enrolled) have free seats and no timetable overlap. |
| **Test data** | - Lab course: `CSC10002_01` (Theory + Practice)<br>- Specialized topic: `CSC15001_01` via `POST /api/registration/sections/register` (`UI-03`) |
| **Test steps** | 1. Authenticate as `24127003`.<br>2. Send `POST /api/registration/sections/register` with `section_id` for `CSC10002_01` and an `idempotency_key` (via `UI-03`).<br>3. Poll `GET /api/registration/operations/{operationId}` until settled.<br>4. Query `GET /api/academic/timetable/mine` (`UI-04`). |
| **Expected result** | 1. `POST /api/registration/sections/register` returns HTTP `202 Accepted` with `operationId`.<br>2. `GET /api/registration/operations/{operationId}` returns `COMMITTED`; Redis seat quota becomes `39/40`, an `ACTIVE` row is persisted in `registration.enrollments`, and an event is queued in `registration.outbox_events`.<br>3. Both Theory and Practice sessions appear on the student's timetable (`UI-04`). |
| **Post-conditions** | `24127003` holds an `ACTIVE` row in `registration.enrollments` for `CSC10002_01`. |

---

### 4.2.6 Test Case TC-12

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-12 |
| **Title** | Verify registration and drop fail at window and drop_deadline boundaries before opening and at/after closing (DT-1 R3, DT-2 R2) |
| **Related requirement / use case** | FR-07, FR-08, BR-01 / UC-03, UC-04 (DT-1 R3, DT-2 R2) |
| **Technique** | BVA / DT-1, DT-2 |
| **Priority** | High |
| **Pre-conditions** | 1. `registration.registration_windows` for `STANDARD` cohort `2024` has `opens_at = 2026-11-01T08:00:00Z`, `drop_deadline = 2026-11-05T17:00:00Z`, `closes_at = 2026-11-07T17:00:00Z`, `status = 'OPEN'`. |
| **Test data** | Timestamps: `opens_at - 1s`, `opens_at`, `drop_deadline - 1s`, `drop_deadline`, `closes_at - 1s`, `closes_at`. |
| **Test steps** | 1. **Unit check:** Evaluate `RegistrationWindow.permits(student, t)` at `opens_at - 1s`, `opens_at`, `closes_at - 1s`, and `closes_at`.<br>2. **API/System check:** Send `POST /api/registration/sections/register` at `opens_at - 1s` and `closes_at`, and send `DELETE /api/registration/sections/{id}` at `drop_deadline - 1s` and `drop_deadline` (or when `status = 'SUSPENDED'`). |
| **Expected result** | 1. **Unit check:** `opens_at - 1s` and `closes_at` return `false`; `opens_at` and `closes_at - 1s` return `true`.<br>2. **API/System check:** `POST .../register` outside `[opens_at, closes_at)` returns `403 Forbidden`; `DELETE .../sections/{id}` succeeds at `drop_deadline - 1s` and returns `403 Forbidden` at `drop_deadline`, leaving `registration.enrollments` unchanged. |
| **Post-conditions** | No enrollment is created or dropped outside the open window. |

---

### 4.2.7 Test Case TC-13

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-13 |
| **Title** | Verify section registration fails with 409 when student is already enrolled in the same section or course (DT-1 R4, R5) |
| **Related requirement / use case** | FR-07, BR-02 / UC-03 (DT-1 R4, R5) |
| **Technique** | Decision Table (DT-1) |
| **Priority** | High |
| **Pre-conditions** | 1. Student `24127003` holds an `ACTIVE` enrollment in `CSC10002_01` in term `2026-1`.<br>2. `CSC10002_02` exists in term `2026-1` with available seats. |
| **Test data** | - Same section (R4): `CSC10002_01`<br>- Different section of same course (R5): `CSC10002_02` |
| **Test steps** | 1. As `24127003`, send `POST /api/registration/sections/register` for `CSC10002_01`.<br>2. As `24127003`, send `POST /api/registration/sections/register` for `CSC10002_02`. |
| **Expected result** | 1. Step 1 is rejected (`409` / `DUPLICATE_ENROLLMENT`).<br>2. Step 2 is rejected (`409` / `DUPLICATE_COURSE_ENROLLMENT`).<br>3. No duplicate enrollment row is created in `registration.enrollments`. |
| **Post-conditions** | `24127003`'s existing `ACTIVE` enrollment in `CSC10002_01` remains unchanged. |

---

### 4.2.8 Test Case TC-14

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-14 |
| **Title** | Verify section registration fails with 409 when section capacity is full (DT-1 R6; 39/40 vs 40/40 and 0/1 vs 1/1) |
| **Related requirement / use case** | FR-07, BR-04 / UC-03 (DT-1 R6, AC-F03-02) |
| **Technique** | BVA / DT-1 |
| **Priority** | High |
| **Pre-conditions** | 1. Section `CSC10002_02` in term `2026-1` has `max_capacity = 1` and `1` `ACTIVE` enrollment (`24127008`).<br>2. Student `24127025` has no `ACTIVE` `CSC10002` enrollment. |
| **Test data** | Section: `CSC10002_02` (`1/1` full) |
| **Test steps** | 1. Authenticate as `24127025`.<br>2. Submit `POST /api/registration/sections/register` for `CSC10002_02` (or via `UI-03`). |
| **Expected result** | 1. Redis Lua (`seat_reserve.lua`) rejects with `CAPACITY_EXCEEDED`, and the API returns HTTP `409 Conflict` (`{"code": "SECTION_CAPACITY_EXCEEDED", "message": "Selected section CSC10002_02 is full"}`).<br>2. Active seat count remains `1/1` and no enrollment is created. |
| **Post-conditions** | Section capacity and existing enrollments remain unchanged. |

---

### 4.2.9 Test Case TC-15

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-15 |
| **Title** | Verify concurrent registration prevents over-allocation when 1 or 0 seats remain under 1, 2 and 50 simultaneous requests |
| **Related requirement / use case** | FR-07, NFR-04 / UC-03 (AC-F03-02, ADR-007) |
| **Technique** | Concurrency / BVA |
| **Priority** | High |
| **Pre-conditions** | 1. Test section A is seeded with `max_capacity = 1` and `0` `ACTIVE` enrollments; Test section B is seeded with `max_capacity = 1` and `1` `ACTIVE` enrollment (`0` seats remaining) in an `OPEN` window.<br>2. `50` distinct student accounts are ready (`NFR-04`). |
| **Test data** | `1`, `2`, and `50` concurrent requests on Section A (1 seat left), plus `50` concurrent requests on Section B (0 seats left), calling `POST /api/registration/sections/register`. |
| **Test steps** | 1. Spawn `1`, `2`, and `50` concurrent requests on Section A waiting on a barrier and release simultaneously.<br>2. Spawn `50` concurrent requests on Section B (`0` seats left) and release simultaneously.<br>3. Collect all outcomes and query `SELECT count(*) FROM registration.enrollments WHERE section_id = $1 AND status = 'ACTIVE'`. |
| **Expected result** | 1. On Section A (1 seat left): exactly `1` request succeeds (`202 Accepted` $\rightarrow$ `COMMITTED`); `0`, `1`, and `49` fail with `409 Conflict` (`SECTION_CAPACITY_EXCEEDED`); PostgreSQL `ACTIVE` count is `1`.<br>2. On Section B (0 seats left): `0` succeed and all `50` fail with `409 Conflict`; PostgreSQL `ACTIVE` count remains `1` (0 over-allocations). |
| **Post-conditions** | Section has 1 `ACTIVE` enrollment and 0 seats available in Redis. |

---

### 4.2.10 Test Case TC-16

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-16 |
| **Title** | Verify section registration detects timetable overlap and displays non-blocking `CONFLICT_DETECTED` amber advisory while permitting submission (BR-03, ADR-004; 09:09 vs 09:10) |
| **Related requirement / use case** | FR-09, BR-03 / UC-03 (AC-F03-03, ADR-004) |
| **Technique** | BVA / DT-1 |
| **Priority** | High |
| **Pre-conditions** | 1. Student `24127003` has an `ACTIVE` enrollment in `MTH00001_01` (Tuesday `07:30–09:10`, term `2026-1`).<br>2. `PHY00002_03` meets Tuesday `08:20–10:00` in term `2026-1` with available seats. |
| **Test data** | - Overlapping section: `PHY00002_03`<br>- Unit boundary times: Meeting A `07:30–09:10` vs Meeting B starting at `09:09` (1-min overlap) and `09:10` (touching, no overlap). |
| **Test steps** | 1. **Unit check:** Evaluate interval-overlap helper at `09:09` vs `09:10`.<br>2. **System/API check:** Sign in as `24127003`, preview `PHY00002_03` in `UI-03`, and inspect the advisory response.<br>3. Click "Confirm Registration" (`POST /api/registration/sections/register`) and verify the action remains enabled and succeeds. |
| **Expected result** | 1. **Unit check:** `09:09` triggers overlap; `09:10` does not overlap.<br>2. **System/API check:** Preview returns `CONFLICT_DETECTED` naming both `MTH00001_01` and `PHY00002_03`, rendered as an amber warning banner in `UI-03` with "Confirm Registration" enabled.<br>3. Submission succeeds (`202 Accepted` $\rightarrow$ `COMMITTED`), enrolling `24127003` in `PHY00002_03` and showing both sessions on `UI-04`. |
| **Post-conditions** | `24127003` holds `ACTIVE` enrollments in both `MTH00001_01` and `PHY00002_03`. |

---

### 4.2.11 Test Case TC-17

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-17 |
| **Title** | Verify enrollment drop releases seat after relational commit and rejects unauthorized, already-dropped, or graded drops (DT-2 R1, R3, R4, R5) |
| **Related requirement / use case** | FR-08, BR-08 / UC-04 (DT-2 R1–R5, SM-01) |
| **Technique** | State Transition / DT-2 |
| **Priority** | High |
| **Pre-conditions** | 1. Student `24127003` holds an `ACTIVE` ungraded enrollment in `CSC15001_01` during an `OPEN` window.<br>2. `24127003` also has a finalized/graded enrollment in term `2025-2`, and Student `24127008` holds an enrollment in `CSC10002_02`. |
| **Test data** | - Valid drop (R5): `DELETE /api/registration/sections/CSC15001_01`<br>- Duplicate drop (R3): second `DELETE` on already `DROPPED` enrollment<br>- Graded drop (R4): `DELETE` on finalized/graded section<br>- Other student's section (R1): `DELETE` on `CSC10002_02` |
| **Test steps** | 1. Send `DELETE /api/registration/sections/CSC15001_01` as `24127003` (R5) and poll `GET /api/registration/operations/{operationId}`.<br>2. Send a second `DELETE` for the same section (R3).<br>3. Attempt `DELETE` on a graded enrollment (R4) and on `CSC10002_02` (R1). |
| **Expected result** | 1. Valid drop returns HTTP `202 Accepted` $\rightarrow$ `COMMITTED` (or `200 OK` if synchronous), transitions `registration.enrollments.status` from `ACTIVE` to `DROPPED` (`dropped_at` set), releases the seat in Redis **after** relational commit (`BR-08`), removes Theory & Practice sessions from `GET /api/academic/timetable/mine`, and emits an outbox event.<br>2. Second drop returns `409 Conflict` (`ALREADY_DROPPED`).<br>3. Graded drop returns `409 Conflict`; dropping another student's enrollment returns `403 Forbidden`. |
| **Post-conditions** | Seat is freed for re-registration and historical `DROPPED` row is retained (`SM-01`). |

---

### 4.2.12 Test Case TC-19

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-19 |
| **Title** | Verify grade entry validation rejects invalid scores (>1 decimal or out of 0.0–10.0) and batches while accepting boundary values 0.0 and 10.0 (DT-3 R2) |
| **Related requirement / use case** | FR-17, BR-09 / UC-08 (DT-3 R2) |
| **Technique** | BVA / EP / DT-3 |
| **Priority** | High |
| **Pre-conditions** | 1. Lecturer `GV001` is signed in and assigned to `CSC10002_01` (`UI-11`).<br>2. `academic.grade_sheets.status = 'DRAFT'`. |
| **Test data** | - Invalid scores: `-0.1`, `10.1`, `8.25` (2 decimals, violates `BR-09` 1-decimal precision), `NaN` / non-numeric<br>- Invalid batches: `scores: []`, duplicate `enrollment_id` in one `PUT /api/grades/sections/{id}` request<br>- Valid boundaries: `0.0`, `0.1`, `9.9`, `10.0` |
| **Test steps** | 1. Send `PUT /api/grades/sections/{id}` with each invalid score (`-0.1`, `10.1`, `8.25`).<br>2. Send `PUT /api/grades/sections/{id}` with an empty list and with a duplicate `enrollment_id`.<br>3. Send `PUT /api/grades/sections/{id}` with boundary valid scores `0.0`, `0.1`, `9.9`, and `10.0`. |
| **Expected result** | 1. Invalid scores and invalid batches return HTTP `400 Bad Request` (`INVALID_SCORE_PRECISION` / `ValidationError`), and no rows in `academic.student_grades` are modified.<br>2. Valid 1-decimal boundary scores `0.0`, `0.1`, `9.9`, and `10.0` are accepted (`200 OK`). |
| **Post-conditions** | Only valid 1-decimal scores (`0.0`–`10.0`) are persisted; invalid batches leave existing grades unchanged. |

---

### 4.2.13 Test Case TC-20

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-20 |
| **Title** | Verify grade save fails with 403/404/409/400 when role, section, assignment, sheet status, or active enrollment rules fail (DT-3 R1, R3–R6) |
| **Related requirement / use case** | FR-17, FR-03, BR-12, BR-13, BR-14 / UC-08 (DT-3 R1, R3–R6, AC-F05-03) |
| **Technique** | Security / Decision Table (DT-3) |
| **Priority** | High |
| **Pre-conditions** | 1. Section `CSC10002_01` is assigned to `GV001` (`DRAFT` sheet), not `GV002`.<br>2. Section `CSC10003_01` has `academic.grade_sheets.status = 'SUBMITTED'`; Section `CSC10001_01` has `status = 'FINALIZED'`. |
| **Test data** | - R1: Student/Staff calls `PUT /api/grades/sections/CSC10002_01`<br>- R3: `GV001` calls `PUT /api/grades/sections/NONEXISTENT_99`<br>- R4: `GV002` calls `PUT /api/grades/sections/CSC10002_01`<br>- R5a: `GV001` edits `SUBMITTED` sheet `CSC10003_01` (or sends stale `version`)<br>- R5b: `GV001` edits `FINALIZED` sheet `CSC10001_01`<br>- R6: Batch with 1 valid `ACTIVE` + 1 `DROPPED` enrollment ID |
| **Test steps** | 1. Execute each request R1, R3, R4, R5a, R5b, and R6 against `PUT /api/grades/sections/{section_code}`. |
| **Expected result** | 1. R1, R4, and R5b (`FINALIZED` sheet) return `403 Forbidden` (R5b returns `"Finalized grades cannot be directly edited. Submit a Grade Rectification Request."` per `AC-F05-03`).<br>2. R5a (`SUBMITTED` sheet / stale `version`) returns `409 Conflict`.<br>3. R3 returns `404 Not Found`.<br>4. R6 returns `400 Bad Request` and **neither** score in the batch is saved (atomic rollback). |
| **Post-conditions** | No prohibited or partial grade changes are persisted. |

---

### 4.2.14 Test Case TC-21

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-21 |
| **Title** | Verify lecturer Draft grade save succeeds for valid 1-decimal scores and avoids duplicate audit history (DT-3 R7) |
| **Related requirement / use case** | FR-17, BR-09 / UC-08 (DT-3 R7) |
| **Technique** | Use Case / DT-3 |
| **Priority** | High |
| **Pre-conditions** | 1. Lecturer `GV001` is signed in and assigned to `CSC10002_01` (`DRAFT` sheet).<br>2. Student `24127003` has an `ACTIVE` enrollment in `CSC10002_01`. |
| **Test data** | Valid 1-decimal score: `8.5`, followed by a repeat save with the identical score `8.5`. |
| **Test steps** | 1. As `GV001`, send `PUT /api/grades/sections/CSC10002_01` setting `24127003`'s score to `8.5`.<br>2. Inspect `academic.student_grades` and `academic.audit_logs`.<br>3. As `GV001`, re-send `PUT /api/grades/sections/CSC10002_01` with the unchanged score `8.5` and re-check `academic.audit_logs`. |
| **Expected result** | 1. Step 1 returns `200 OK`, stores `8.5` in `academic.student_grades`, and creates 1 audit entry in `academic.audit_logs`.<br>2. Draft scores remain hidden from official student transcripts (`FINALIZED` only).<br>3. Re-saving unchanged `8.5` adds no duplicate `academic.audit_logs` entry. |
| **Post-conditions** | `academic.student_grades` stores `8.5` in `DRAFT` state with `updated_by = GV001`. |

---

### 4.2.15 Test Case TC-23

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-23 |
| **Title** | Verify primary lecturer submits completed Draft grade sheet (100% rubric weights, no missing scores) and restricts TA submission |
| **Related requirement / use case** | FR-18, BR-10, BR-12, BR-14 / UC-14 (AC-F05-01, AC-F05-04, SD-04, SM-02) |
| **Technique** | State Transition / BVA |
| **Priority** | High |
| **Pre-conditions** | 1. `GV001` is assigned as `PRIMARY` (`role = 'PRIMARY'`) and `TA001` as `TA` (`role = 'TA'`) to `CSC10002_01` (`DRAFT` sheet, `UI-11`).<br>2. Components: Attendance (10%), Midterm (30%), Lab (20%), Final (40%) = 100%. |
| **Test data** | - Unauthorized role: `TA001` calls `POST /api/grades/sections/CSC10002_01/submit`<br>- Invalid rubric/scores: weights summing to `90%` or `110%`, or 1 student with `score = NULL`<br>- Valid submission: `GV001` with 100% weights and all scores populated (`0.0`–`10.0`) |
| **Test steps** | 1. As `TA001`, send `POST /api/grades/sections/CSC10002_01/submit`.<br>2. As `GV001`, attempt submit with weights summing to `90%`, then with a missing student score.<br>3. Complete all scores with 100% weights and as `GV001` submit `POST /api/grades/sections/CSC10002_01/submit`. |
| **Expected result** | 1. `TA001` is rejected with `403 Forbidden` (`"Only the designated Primary Lecturer can submit section grade sheets"`, `AC-F05-04`).<br>2. Incomplete scores or weights != 100% are rejected with `422 Unprocessable Entity` / `400 Bad Request` (`DRAFT` retained).<br>3. Valid submission by `GV001` transitions `academic.grade_sheets.status` from `DRAFT` to `SUBMITTED`, locks editing for `GV001` and `TA001`, appends `academic.audit_logs`, and queues an outbox event. |
| **Post-conditions** | Grade sheet is in `SUBMITTED` state awaiting Academic Affairs review. |

---

### 4.2.16 Test Case TC-24

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-24 |
| **Title** | Verify Academic Affairs finalizes Submitted grade sheet (updating official GPA/credits) or returns it to Draft for correction with mandatory comment |
| **Related requirement / use case** | FR-15, FR-19, BR-11, BR-12 / UC-09, UC-15 (AC-F05-02, SD-05, SM-02, PA3 Change #10) |
| **Technique** | State Transition |
| **Priority** | High |
| **Pre-conditions** | 1. `CSC10002_01` grade sheet is `SUBMITTED` in `academic.grade_sheets` (`UI-14`).<br>2. Academic Affairs officer `AA001` is signed in. |
| **Test data** | - Return for correction: `POST /api/grades/sections/CSC10002_01/return` with empty comment (invalid) and `"Missing lab penalty check"` (valid)<br>- Finalize: `POST /api/grades/sections/CSC10002_01/finalize` |
| **Test steps** | 1. As `AA001`, send `POST .../return` with empty comment, then with `"Missing lab penalty check"`.<br>2. Re-submit the sheet as `GV001`, then as `AA001` send `POST /api/grades/sections/CSC10002_01/finalize`.<br>3. As `24127003`, query `GET /api/grades/mine` (`UI-06`). |
| **Expected result** | 1. Empty return comment returns `400 Bad Request`; valid return transitions `SUBMITTED -> DRAFT`, unlocks `UI-11`, and notifies `GV001`.<br>2. Finalize transitions `SUBMITTED -> FINALIZED`, publishes official grades to `GET /api/grades/mine`, recalculates semester/cumulative GPA (rounded to 2 decimals per `BR-11`) and earned credits, and emits `GradeFinalizedEvent` in `academic.outbox_events`. |
| **Post-conditions** | Grade sheet is `FINALIZED` (immutable except via `academic.grade_correction_logs`). |

---

### 4.2.17 Test Case TC-25

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-25 |
| **Title** | Verify document request submission validates request type and purpose length boundaries (0, 1, 1000, 1001 Unicode chars) |
| **Related requirement / use case** | FR-21 / UC-10 (AC-F06-01) |
| **Technique** | BVA / EP |
| **Priority** | Medium |
| **Pre-conditions** | 1. Student `24127003` is signed in (`UI-07`).<br>2. `affairs.request_types` is seeded with the 14 supported PA3 request types (`UI-07` / PA3 Change #4). |
| **Test data** | - Representative valid types (from 14 supported types): `ENROLLMENT_VERIFICATION`, `OFFICIAL_TRANSCRIPT`, `MILITARY_POSTPONEMENT`, `TUITION_EXTENSION`; invalid: `"INVALID_TYPE"`, `""`<br>- Purposes: `""`, `"   "`, `"  cần hồ sơ  "`, `"😀".repeat(1000)`, `"😀".repeat(1001)` |
| **Test steps** | 1. Send `POST /api/affairs/requests` with invalid `request_type_code` and with empty/whitespace `purpose`.<br>2. Send `POST /api/affairs/requests` with `"  cần hồ sơ  "`, 1000-code-point, and 1001-code-point strings. |
| **Expected result** | 1. Invalid `request_type_code`, empty/whitespace `purpose`, and `1001` code-point `purpose` return `400 Bad Request` (`ValidationError`).<br>2. `"  cần hồ sơ  "` trims to `"cần hồ sơ"` and succeeds (`201 Created` with `SUBMITTED` status in `affairs.student_requests` and initial `affairs.request_revisions` + `affairs.request_history`); `1000` code points succeeds (`201`). |
| **Post-conditions** | Invalid submissions create no rows in `affairs.student_requests`. |

---

### 4.2.16 Test Case TC-27

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-27 |
| **Title** | Verify staff decision approves or rejects pending request and rejects unauthorized, invalid, missing, or already-decided requests (DT-4 R1–R6) |
| **Related requirement / use case** | FR-22, FR-23, BR-15 / UC-11 (DT-4 R1–R6, AC-F06-02, SM-03) |
| **Technique** | State Transition / Decision Table (DT-4) |
| **Priority** | High |
| **Pre-conditions** | 1. Student `24127003` has submitted request `<requestId>` (`status = 'UNDER_REVIEW'` in `affairs.student_requests`).<br>2. Staff `NV001` is signed in (`UI-13`). |
| **Test data** | - Valid decision (R6): `status = "APPROVED"`, `reason = "Verified and ready for pickup."`<br>- Negative cases: student caller (R1), invalid status/empty reason (R2–R3), missing ID (R4), already decided / stale `version` (R5). |
| **Test steps** | 1. As `NV001`, send `PATCH /api/affairs/requests/<requestId>` with `status = "APPROVED"`, expected `version`, and valid `reason` (R6).<br>2. As `24127003`, call `GET /api/affairs/requests/<requestId>` (`UI-07`).<br>3. Send `PATCH /api/affairs/requests/<requestId>` again (R5), and test R1–R4. |
| **Expected result** | 1. Status transitions to `APPROVED` (`200 OK`), an `affairs.request_history` row and `affairs.outbox_events` entry are appended, and `24127003` sees `APPROVED` with staff comment.<br>2. Re-decision / stale `version` (R5) returns `409 Conflict`, preserving the first decision; R1 returns `403`, R2–R3 return `400`, R4 returns `404`. |
| **Post-conditions** | Request is in `APPROVED` state with immutable `affairs.request_history` (`BR-15`). |

---

### 4.2.17 Test Case TC-30

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-30 |
| **Title** | Verify tuition charge and payment validation reject out-of-range VND amounts, future dates (> +60s), and invalid text lengths |
| **Related requirement / use case** | FR-27 / UC-06, UC-07 |
| **Technique** | BVA / EP / DT-3 |
| **Priority** | Medium |
| **Pre-conditions** | 1. Staff `NV001` is signed in (`UI-18`). |
| **Test data** | - Invalid amounts: `0`, `-1`, `1000000001`<br>- Valid boundary amounts: `1`, `400000`, `1000000000`<br>- Dates: `now + 59s` (valid) vs `now + 61s` (rejected)<br>- Text lengths: description `0` vs `1`..`200` vs `201` chars (`affairs.tuition_items.description VARCHAR(200)`) |
| **Test steps** | 1. Send `POST /api/affairs/tuition/charges` and `POST /api/affairs/tuition/payments` with invalid boundary amounts, future `recorded_at > now + 60s`, and out-of-range text lengths.<br>2. Send valid boundary values (`1`, `1000000000`, `now + 59s`, `200` chars). |
| **Expected result** | 1. All invalid amounts, `> +60s` future dates, empty description, and `> 200` char descriptions return `400 Bad Request`.<br>2. Valid boundary values succeed (`201 Created`). |
| **Post-conditions** | No invalid tuition records are persisted in `affairs.tuition_items` or `affairs.payment_records`. |

---

### 4.2.18 Test Case TC-31

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-31 |
| **Title** | Verify staff payment update and voiding handle role, missing fields, non-existent/voided payment, and balance recalculation (DT-6 R1–R7) |
| **Related requirement / use case** | FR-27 / UC-07 (DT-6 R1–R7) |
| **Technique** | State Transition / Decision Table (DT-6) |
| **Priority** | Medium |
| **Pre-conditions** | 1. Staff `NV001` is signed in (`UI-18`).<br>2. Student `24127003` has an invoice in `affairs.tuition_invoices` with a `RECORDED` payment `<paymentId>` in `affairs.payment_records`. |
| **Test data** | - Void (R7): `PATCH /api/affairs/tuition/payments/<paymentId>` with `status = "VOID"` and `void_reason`<br>- Replacement payment (R6): `POST /api/affairs/tuition/payments` with `replaces_payment_id = <paymentId>`, `amount = 500000`<br>- Negative cases: non-staff (R1), empty payload (R2), invalid field (R3), missing ID (R4), void an already `VOID` payment (R5). |
| **Test steps** | 1. Void `<paymentId>` (`status = 'VOID'`) and record replacement `500000` VND (R6, R7).<br>2. Query `GET /api/affairs/tuition/mine` (as `24127003`) to verify balance.<br>3. Attempt to edit/void the already `VOID` `<paymentId>` (R5), plus R1–R4. |
| **Expected result** | 1. Void and replacement succeed (`200 OK` / `201 Created`) in `affairs.payment_records`.<br>2. `VOID` payment is excluded from paid total and outstanding balance recalculates.<br>3. Editing/voiding a `VOID` payment returns `409 Conflict` (R5); R1 returns `403`, R2–R3 return `400`, R4 returns `404`. |
| **Post-conditions** | Term paid total and balance status reflect only `RECORDED` payments. |

---

### 4.2.19 Test Case TC-34

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-34 |
| **Title** | Verify portal UI renders without horizontal overflow across 375px, 768px, and 1280px+ viewports and meets WCAG 2.1 AA |
| **Related requirement / use case** | NFR-08, NFR-10 |
| **Technique** | Boundary Value Analysis (BVA) / Visual |
| **Priority** | Medium |
| **Pre-conditions** | 1. Target production/staging UI is deployed (`UI-01`–`UI-18`). |
| **Test data** | Viewports: `375 × 812` (Mobile), `768 × 1024` (Tablet), `1280 × 800` (Desktop) |
| **Test steps** | 1. Open key screens (`UI-01`, `UI-03`, `UI-04`, `UI-06`, `UI-07`, `UI-11`) at `375px`, `768px`, and `1280px`.<br>2. Check `document.documentElement.scrollWidth <= window.innerWidth`.<br>3. Run Axe-core / Lighthouse Accessibility audit and keyboard-only navigation check. |
| **Expected result** | 1. `0` horizontal scrollbars or broken layouts across all three breakpoints (NFR-08).<br>2. Contrast `>= 4.5:1`, 100% keyboard operability, and Lighthouse Accessibility `>= 95/100` (NFR-10). |
| **Post-conditions** | None (read-only UI verification). |

---

### 4.2.20 Test Case TC-35

| Field | Details |
| :--- | :--- |
| **Test case ID** | TC-35 |
| **Title** | Verify enrollment persistence rolls back cleanly on outbox failure and retries relay delivery without partial or duplicate records |
| **Related requirement / use case** | NFR-11 |
| **Technique** | Error Guessing / Integration |
| **Priority** | High |
| **Pre-conditions** | 1. PostgreSQL test database is migrated and seeded with a section having `max_capacity = 1`.<br>2. `notification-worker` / outbox relay is configured with a mock Redis Streams publisher that fails on the first flush attempt. |
| **Test data** | - Simulated outbox constraint failure on `registration.outbox_events` during section registration.<br>- Simulated transient Redis outage during stream relay flush followed by retry. |
| **Test steps** | 1. Inject a `registration.outbox_events` insert failure and execute registration (`POST /api/registration/sections/register`).<br>2. Remove the constraint, execute registration then drop (`DELETE /api/registration/sections/{id}`).<br>3. Run the relay flush while Redis returns an error, then retry after recovery. |
| **Expected result** | 1. Failed outbox insert rolls back the `registration.enrollments` transaction so the seat remains available (retry succeeds).<br>2. Failed relay flush publishes `0` events and preserves `registration.outbox_events` rows; retry publishes both events (`ADD`, `DROP`) with identical payloads and event IDs. |
| **Post-conditions** | Zero partial/lost enrollments and consistent event delivery. |
