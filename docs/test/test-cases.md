# Portal67 test cases

Source: [T02-PA4 §§4–5](https://github.com/zeeptobean/introse-portal67/blob/eb423c6/pa/PA4/T02-PA4.pdf). Automation flags reflect the plan. No execution results are recorded here. Use [design notes](test-design.md) for conflicts and [fixtures](test-data.md) for local identities. See also [scenarios](test-scenarios.md), [level cases](test-level-cases.md) and the [test plan](test-plan.md).

| ID | Verify that… | Requirements and use cases | Technique | Priority | Automated? |
|---|---|---|---|---|---|
| TC-01 | sign-in succeeds when valid institutional credentials (MSSV/MSCB) and active account are provided (DT-5 R5, Student/ Lecturer/ Staff) | FR-01 / UC-01 | EP / DT-5 | High | Yes |
| TC-02 | sign-in normalizes institutional identifier / email case and outer whitespace when entered | FR-01 / UC-01 | EP | Medium | Yes |
| TC-03 | sign-in is rate-limited when attempts exceed 5 per identifier or 30 per IP within 15 minutes (DT-5 R1) | FR-01 / UC-01 | BVA / DT-5 | High | Yes |
| TC-04 | sign-in returns identical 401 message when identifier is unknown or password is wrong (DT-5 R2, R3) | FR-01 / UC-01 | DT-5 | High | Yes |
| TC-05 | sign-in fails with 403 when user account is inactive (DT-5 R4) | FR-01 / UC-01 | DT-5 | High | Yes |
| TC-06 | access control enforces role and ownership across student, lecturer, staff, and unauthenticated requests (DT-7 R1–R10) | FR-03, NFR-07 / UC-01 | Security / DT-7 | High | Yes |
| TC-07 | student dashboard aggregates daily schedule, GPA, earned credits, pending requests, and announcements when loaded | FR-04 / UC-13 | Use Case | High | No |
| TC-08 | section catalog search and filtering display eligible offerings and meeting details when term is selected | FR-06 / UC-02 | Use Case | High | Yes |
| TC-09 | section registration succeeds when seat is free, window is open, and no conflict exists (DT-1 R8, integrated Theory + Practice) | FR-07, BR-07 / UC-03 | Use Case / DT-1 | High | Yes |
| TC-10 | section registration fails with 403 when caller is non-student or inactive student (DT-1 R1) | FR-07, FR-03 / UC-03 | DT-1 | High | Yes |
| TC-11 | section registration fails with 404 when target section does not exist (DT-1 R2) | FR-07 / UC-03 | DT-1 | Medium | Yes |
| TC-12 | registration and drop fail at window and drop_deadline boundaries before opening and at/after closing (DT-1 R3, DT-2 R2) | FR-07, FR-08, BR-01 / UC-03, UC-04 | BVA / DT-1, DT-2 | High | Yes |
| TC-13 | section registration fails with 409 when student is already enrolled in the same section or course (DT-1 R4, R5) | FR-07, BR-02 / UC-03 | DT-1 | High | Yes |
| TC-14 | section registration fails with 409 when section capacity is full (DT-1 R6, 39/40 vs 40/40 and 0/1 vs 1/1) | FR-07, BR-04 / UC-03 | BVA / DT-1 | High | Yes |
| TC-15 | concurrent registration prevents over-allocation when 1 or 0 seats remain under 1, 2 and 50 simultaneous requests | FR-07, NFR-04 / UC-03 | Concurrency / BVA | High | Yes |
| TC-16 | section registration detects timetable overlap and displays non-blocking CONFLICT_DETECTED amber advisory while permitting submission (BR-03, ADR-004, 09:09 vs 09:10) | FR-09, BR-03 / UC-03 | BVA / DT-1 | High | Yes |
| TC-17 | enrollment drop releases seat after relational commit and rejects unauthorized, already-dropped, or graded drops (DT-2 R1, R3, R4, R5) | FR-08, BR-08 / UC-04 | State Transition / DT-2 | High | Yes |
| TC-18 | weekly timetable displays enrolled Theory and Practice meetings and marks overlapping sessions | FR-13, BR-07 / UC-05 | Use Case | High | Yes |
| TC-19 | grade entry validation rejects invalid scores (>1 decimal or out of 0.0–10.0) and batches while accepting boundary values 0.0 and 10.0 (DT-3 R2) | FR-17, BR-09 / UC-08 | BVA / EP / DT-3 | High | Yes |
| TC-20 | grade save fails with 403/404/409/400 when role, section, assignment, sheet status, or active enrollment rules fail (DT-3 R1, R3–R6) | FR-17, FR-03, BR-12, BR-13, BR-14 / UC-08 | Security / DT-3 | High | Yes |
| TC-21 | lecturer Draft grade save succeeds for valid 1-decimal scores and avoids duplicate audit history (DT-3 R7) | FR-17, BR-09 / UC-08 | Use Case / DT-3 | High | Yes |
| TC-22 | letter-grade conversion and GPA calculation handle boundary scores, rounding, retaken courses, and zero graded credits | FR-15, BR-11 / UC-09 | BVA / EP | High | Yes |
| TC-23 | primary lecturer submits completed Draft grade sheet (100% rubric weights, no missing scores) and restricts TA submission | FR-18, BR-10, BR-12, BR-14 / UC-14 | State Transition / BVA | High | No |
| TC-24 | Academic Affairs finalizes Submitted grade sheet (updating official GPA/ credits) or returns it to Draft for correction with mandatory comment | FR-15, FR-19, BR-11, BR-12 / UC-09, UC-15 | State Transition | High | No |
| TC-25 | document request submission validates request type and purpose length boundaries (0, 1, 1000, 1001 Unicode chars) | FR-21 / UC-10 | BVA / EP | Medium | Yes |
| TC-26 | student tracks submitted document request status and history in My Requests | FR-23 / UC-10 | Use Case | High | Yes |
| TC-27 | staff decision approves or rejects pending request and rejects unauthorized, invalid, missing, or concurrent stale-version requests (DT-4 R1–R6) | FR-22, FR-23, BR-15 / UC-11 | State Transition / DT-4 | High | Yes |
| TC-28 | term registration window setup rejects invalid opens_at, drop_deadline, and closes_at boundary dates | FR-25 / UC-16 | BVA | High | No |
| TC-29 | course and section setup validates credits, capacity, weekday (2–8), meeting times, and capacity reduction below active count | FR-26 / UC-12 | BVA | High | No |
| TC-30 | tuition charge and payment validation reject out-of-range VND amounts, future dates (> +60s), invalid description lengths (>200 chars), and check 5 balance statuses | FR-27 / UC-06, UC-07 | BVA / EP | Medium | Yes |
| TC-31 | staff payment voiding and replacement (replaces_payment_id) handle role, missing fields, voided payment, and 5 term balance statuses (DT-6 R1–R7) | FR-27 / UC-07 | State Transition / DT-6 | Medium | Yes |
| TC-32 | lifecycle events dispatch asynchronous in-app notifications via Redis Streams consumer | FR-28 / UC-18 | Integration / Use Case | High | No |
| TC-33 | staff announcement broadcast publishes markdown announcement to intended audience dashboards | FR-29 / UC-17 | Use Case | High | No |
| TC-34 | portal UI renders without horizontal overflow across 375px, 768px, and 1280px+ viewports and meets WCAG 2.1 AA | NFR-08, NFR-10 | BVA / Visual | Medium | Yes |
| TC-35 | enrollment persistence rolls back cleanly on outbox failure and retries relay delivery without partial or duplicate records | NFR-11 | Error Guessing / Integration | High | Yes |
| TC-36 | read and concurrent registration endpoints meet p95 latency and throughput targets under k6 load | NFR-01, NFR-02, NFR-03 | Performance | Medium | Yes |
| TC-37 | flash-crowd registration CPU saturation causes 0% cascade failure on grade and affairs endpoints | NFR-15 | Fault Isolation | Medium | Yes |
| TC-38 | stored user passwords are hashed using Argon2id (64 MB, 3 iterations, 2 threads) | NFR-05 | Security | High | No |
| TC-39 | clean Docker Compose multi-service startup reaches healthy operational state within 60s | NFR-14 | Portability | High | No |
| TC-40 | sign-in succeeds via institutional OAuth/ SSO callback for pre-provisioned account and rejects unprovisioned identity | FR-01, BR-20 / UC-01 | Use Case | High | Yes |
| TC-41 | registration rejects Standard student enrolling in Project-based section with 403 Forbidden (BR-06, ADR-008) | FR-06, FR-07, BR-06 / UC-03 | EP / Security | High | Yes |
| TC-42 | administrative request clarification (REQUIRES_INFORMATION -> SUBMITTED) preserves history and approved fulfillment transitions to COMPLETED | FR-22, FR-23, BR-15, BR-16 / UC-10, UC-11 | State Transition | High | No |
| TC-43 | JWT Access Token is rejected (401) after 901s (> 15 min) and Refresh Token expires after > 7 days | NFR-06 | BVA / Security | High | Yes |
| TC-44 | production frontend gzipped JS+CSS bundle is &lt;= 450 KB and Lighthouse 4G FCP is &lt;= 1.5s | NFR-09 | Performance | Medium | Yes |
| TC-45 | / health endpoint on all 5 Go microservices returns HTTP 200 in &lt;= 50 ms  | NFR-12 | Observability | Medium | Yes |

## Case specifications

### TC-01

| Test Case | TC-01 · Verify sign-in succeeds when valid institutional credentials (MSSV/ MSCB) and active account are provided (DT-5 R5, Student/ Lecturer/ Staff) |
|---|---|
| Related Use Case / Requirement | FR-01 / UC-01 (DT-5 R5, AC-F01-01, ADR-003) |
| Technique | EP / DT-5 |
| Priority | High |
| Context | 1. auth.accounts, auth.passwords, and auth.account_roles are seeded with active pre-provisioned accounts (Student A, GV001, NV001).<br>2. User is unauthenticated on UI-01 (Sign in) and within rate limits. |
| Input Data | • Student: Student A / fixture-secret<br>• Lecturer: GV001 / fixture-secret<br>• Staff: NV001 / fixture-secret |
| Test Steps | 1. Submit POST /api/auth/login (or sign in via UI-01) with institutional identifier and password.<br>2. Inspect HTTP response status and returned JWT tokens (access_token, refresh_token).<br>3. Call GET /api/auth/me with Authorization: Bearer &lt;access_token>.<br>4. Verify redirection to the role's start screen (UI-02 for student, UI-10 for lecturer, UI-12 for staff).<br>5. Repeat for each role. |
| Expected Output | 1. Login returns HTTP 200 OK with Access Token (TTL &lt;= 15 min) and Refresh Token (TTL &lt;= 7 days).<br>2. Access Token claims contain sub, role, and student_id/ staff_id (plus program_track/ cohort for students).<br>3. GET /api/auth/me returns the matching user and role, user lands on UI-02, UI-10, or UI-12. |
| Postconditions | An active authenticated JWT session exists for the tested user role.  |

### TC-03

| Test Case | TC-03 · Verify sign-in is rate-limited when attempts exceed 5 per identifier or 30 per IP within 15 minutes (DT-5 R1) |
|---|---|
| Related Use Case / Requirement | FR-01 / UC-01 (DT-5 R1) |
| Technique | BVA / DT-5 |
| Priority | High |
| Context | 1. Auth rate limiter is configured with loginAttemptsPerIdentifier = 5, loginAttemptsPerIP = 30, loginWindow = 15m.<br>2. No prior failed attempts exist for the test identifier/ IP. |
| Input Data | Identifier: Student A Wrong password: invalid-secret (attempts 1–5), then valid password fixture-secret (attempt 6), plus 31st attempt from same IP across distinct identifiers, and 1st attempt after 15-minute window reset. |
| Test Steps | 1. Submit 5 failed POST /api/auth/login requests for Student A.<br>2. Submit a 6th request for Student A with the correct password.<br>3. From a single IP, submit 30 requests across different identifiers, then submit a 31st request.<br>4. Advance/ wait past the 15-minute window and submit a login request with valid credentials. |
| Expected Output | 1. Attempts 1–5 are processed (not rate-limited).<br>2. Attempt 6 for the same identifier and attempt 31 for the same IP are rejected with HTTP 429 Too Many Requests (Retry-After set).<br>3. After the 15-minute window resets, sign-in succeeds with HTTP 200 and clears the identifier counter. |
| Postconditions | Rate-limiter counters reset after window expiry or successful login.  |

### TC-04

| Test Case | TC-04 · Verify sign-in returns identical 401 message when identifier is unknown or password is wrong (DT-5 R2, R3) |
|---|---|
| Related Use Case / Requirement | FR-01 / UC-01 (DT-5 R2, R3) |
| Technique | DT-5 |
| Priority | High |
| Context | 1. Student A exists in auth.accounts. 2. 99999999 does not exist in auth.accounts. |
| Input Data | • Unknown identifier (R2): 99999999 / fixture-secret<br>• Wrong password (R3): Student A / invalid-secret |
| Test Steps | 1. Send POST /api/auth/login with 99999999 and fixture-secret.<br>2. Send POST /api/auth/login with Student A and invalid-secret.<br>3. Compare HTTP status codes and error messages. |
| Expected Output | 1. Both requests return HTTP 401 Unauthorized.<br>2. Both responses return the identical error message "invalid identifier or password" so account existence is not leaked.<br>3. No JWT tokens are issued. |
| Postconditions | User remains unauthenticated.  |

### TC-06

| Test Case | TC-06 · Verify access control enforces role and ownership across student, lecturer, staff, and unauthenticated requests (DT-7 R1–R10) |
|---|---|
| Related Use Case / Requirement | FR-03, NFR-07 / UC-01 (DT-7, AC-F01-02) |
| Technique | Security / DT-7 |
| Priority | High |
| Context | 1. Seeded accounts exist for Student A, Student B, Lecturer (GV001, GV002), and Affairs/ Academic Staff (NV001).<br>2. Student B owns a document request &lt;studentB_req> and an active enrollment in section &lt;studentB_sec>, section CSC13002_01 is assigned to GV001. |
| Input Data | • R10: unauthenticated GET /api/grades/mine -> 401<br>• R1: Student A GET /api/grades/mine -> 200 with own rows only<br>• R2: Student A GET /api/affairs/requests/&lt;studentB_req> -> 403<br>• R3: Student A DELETE /api/registration/sections/&lt;studentB_sec> -> 403<br>• R4: Student A GET /api/affairs/requests/queue -> 403<br>• R5: Student A PUT /api/grades/sections/CSC13002_01 -> 403<br>• R6: GV001 PUT /api/grades/sections/&lt;GV002_section> -> 403<br>• R7: Lecturer POST /api/registration/sections/register -> 403<br>• R8: Staff GET /api/affairs/requests/queue -> 200<br>• R9: Staff PUT /api/grades/sections/CSC13002_01 -> 403 |
| Test Steps | 1. Send GET /api/grades/mine with no Bearer token and with an expired token (R10).<br>2. Sign in as Student A, read own grades (R1), then send GET /api/affairs/requests/queue (R4).<br>3. As Student A, request Student B's &lt;studentB_req> (R2), attempt to drop Student B's &lt;studentB_sec> (R3), and attempt PUT /api/grades/sections/CSC13002_01 (R5).<br>4. Sign in as GV001, attempt a grade save on a section assigned to GV002 (R6), then POST /api/registration/sections/register (R7).<br>5. Sign in as NV001, list the staff request queue (R8), then attempt PUT /api/grades/sections/CSC13002_01 (R9). |
| Expected Output | 1. Unauthenticated/ expired requests return HTTP 401 (R10).<br>2. Own-data and staff queue requests return HTTP 200 with only authorized rows (R1, R8).<br>3. Cross-role and cross-student IDOR requests return HTTP 403 Forbidden ({"code": "FORBIDDEN", "message": "Insufficient permissions"}) with 0 private data leaks and leave Student B's records unchanged (R2–R7, R9). |
| Postconditions | No unauthorized data is exposed or mutated.  |

### TC-09

| Test Case | TC-09 · Verify section registration succeeds when seat is free, window is open, and no conflict exists (DT-1 R8, integrated Theory + Practice) |
|---|---|
| Related Use Case / Requirement | FR-07, BR-07 / UC-03 (DT-1 R8, AC-F03-01) |
| Technique | Use Case / DT-1 |
| Priority | High |
| Context | 1. Student Student A (STANDARD track) is signed in.<br>2. Term 2026-1 registration window for STANDARD is OPEN in registration.registration_windows.<br>3. Lab course CSC10002_01 (has_lab = TRUE, capacity 40, 38/40 enrolled) and specialized topic CSC15001_01 (capacity 25, 20/25 enrolled) have free seats and no timetable overlap. |
| Input Data | • Lab course: CSC10002_01 (Theory + Practice)<br>• Specialized topic: CSC15001_01 via POST /api/registration/sections/register (UI-03) |
| Test Steps | 1. Authenticate as Student A.<br>2. Send POST /api/registration/sections/register with section_id for CSC10002_01 and an idempotency_key (via UI-03).<br>3. Poll GET /api/registration/operations/{operationId} until settled.<br>4. Query GET /api/academic/timetable/mine (UI-04). |
| Expected Output | 1. POST /api/registration/sections/register returns HTTP 202 Accepted with operationId.<br>2. GET /api/registration/operations/{operationId} returns COMMITTED, Redis seat quota becomes 39/40, an ACTIVE row is persisted in registration.enrollments, and an event is queued in registration.outbox_events.<br>3. Both Theory and Practice sessions appear on the student's timetable (UI-04). |
| Postconditions | Student A holds an ACTIVE row in registration.enrollments for CSC10002_01.  |

### TC-12

| Test Case | TC-12 · Verify registration and drop fail at window and drop_deadline boundaries before opening and at/ after closing (DT-1 R3, DT-2 R2) |
|---|---|
| Related Use Case / Requirement | FR-07, FR-08, BR-01 / UC-03, UC-04 (DT-1 R3, DT-2 R2) |
| Technique | BVA / DT-1, DT-2 |
| Priority | High |
| Context | 1. registration.registration_windows for STANDARD cohort 2024 has opens_at = 2026-11-01T08:00:00Z, drop_deadline = 2026-11-05T17:00:00Z, closes_at = 2026-11-07T17:00:00Z, status = 'OPEN'. |
| Input Data | Timestamps: opens_at -1s, opens_at, drop_deadline -1s, drop_deadline, closes_at -1s, closes_at. |
| Test Steps | 1. Unit check: Evaluate RegistrationWindow.permits(student, t) at opens_at -1s, opens_at, closes_at -1s, and closes_at.<br>2. API/ System check: Send POST /api/registration/sections/register at opens_at -1s and closes_at, and send DELETE /api/registration/sections/{id} at drop_deadline -1s and drop_deadline (or when status = 'SUSPENDED'). |
| Expected Output | 1. Unit check: opens_at -1s and closes_at return false, opens_at and closes_at -1s return true.<br>2. API/ System check: POST .../ register outside [opens_at, closes_at) returns 403 Forbidden, DELETE .../ sections/ {id} succeeds at drop_deadline -1s and returns 403 Forbidden at drop_deadline, leaving registration.enrollments unchanged. |
| Postconditions | No enrollment is created or dropped outside the open window.  |

### TC-13

| Test Case | TC-13 · Verify section registration fails with 409 when student is already enrolled in the same section or course (DT-1 R4, R5) |
|---|---|
| Related Use Case / Requirement | FR-07, BR-02 / UC-03 (DT-1 R4, R5) |
| Technique | DT-1 |
| Priority | High |
| Context | 1. Student Student A holds an ACTIVE enrollment in CSC10002_01 in term 2026-1.<br>2. CSC10002_02 exists in term 2026-1 with available seats. |
| Input Data | • Same section (R4): CSC10002_01<br>• Different section of same course (R5): CSC10002_02 |
| Test Steps | 1. As Student A, send POST /api/registration/sections/register for CSC10002_01.<br>2. As Student A, send POST /api/registration/sections/register for CSC10002_02. |
| Expected Output | 1. Step 1 is rejected (409 / DUPLICATE_ENROLLMENT).<br>2. Step 2 is rejected (409 / DUPLICATE_COURSE_ENROLLMENT).<br>3. No duplicate enrollment row is created in registration.enrollments. |
| Postconditions | Student A's existing ACTIVE enrollment in CSC10002_01 remains unchanged.  |

### TC-14

| Test Case | TC-14 · Verify section registration fails with 409 when section capacity is full (DT-1 R6, 39/40 vs 40/40 and 0/1 vs 1/1) |
|---|---|
| Related Use Case / Requirement | FR-07, BR-04 / UC-03 (DT-1 R6, AC-F03-02) |
| Technique | BVA / DT-1 |
| Priority | High |
| Context | 1. Section CSC10002_02 in term 2026-1 has max_capacity = 1 and 1 ACTIVE enrollment (Student B).<br>2. Student Student B has no ACTIVE CSC10002 enrollment. |
| Input Data | Section: CSC10002_02 (1/1 full) |
| Test Steps | 1. Authenticate as Student B.<br>2. Submit POST /api/registration/sections/register for CSC10002_02 (or via UI-03). |
| Expected Output | 1. Redis Lua (seat_reserve.lua) rejects with CAPACITY_EXCEEDED, and the API returns HTTP 409 Conflict ({"code": "SECTION_CAPACITY_EXCEEDED", "message": "Selected section CSC10002_02 is full"}).<br>2. Active seat count remains 1/1 and no enrollment is created. |
| Postconditions | Section capacity and existing enrollments remain unchanged.  |

### TC-15

| Test Case | TC-15 · Verify concurrent registration prevents over-allocation when 1 or 0 seats remain under 1, 2 and 50 simultaneous requests |
|---|---|
| Related Use Case / Requirement | FR-07, NFR-04 / UC-03 (AC-F03-02, ADR-007) |
| Technique | Concurrency / BVA |
| Priority | High |
| Context | 1. Test section A is seeded with max_capacity = 1 and 0 ACTIVE enrollments, Test section B is seeded with max_capacity = 1 and 1 ACTIVE enrollment (0 seats remaining) in an OPEN window. 2. 50 distinct student accounts are ready (NFR-04). |
| Input Data | 1, 2, and 50 concurrent requests on Section A (1 seat left), plus 50 concurrent requests on Section B (0 seats left), calling POST /api/registration/sections/register. |
| Test Steps | 1. Spawn 1, 2, and 50 concurrent requests on Section A waiting on a barrier and release simultaneously.<br>2. Spawn 50 concurrent requests on Section B (0 seats left) and release simultaneously.<br>3. Collect all outcomes and query SELECT count(*) FROM registration.enrollments WHERE section_id = $1 AND status = 'ACTIVE'. |
| Expected Output | 1. On Section A (1 seat left): exactly 1 request succeeds (202 Accepted → COMMITTED), 0, 1, and 49 fail with 409 Conflict (SECTION_CAPACITY_EXCEEDED), PostgreSQL ACTIVE count is 1.<br>2. On Section B (0 seats left): 0 succeed and all 50 fail with 409 Conflict, PostgreSQL ACTIVE count remains 1 (0 over-allocations). |
| Postconditions | Section has 1 ACTIVE enrollment and 0 seats available in Redis.  |

### TC-16

| Test Case | TC-16 · Verify section registration detects timetable overlap and displays non-blocking CONFLICT_DETECTED amber advisory while permitting submission (BR-03, ADR-004, 09:09 vs 09:10) |
|---|---|
| Related Use Case / Requirement | FR-09, BR-03 / UC-03 (AC-F03-03, ADR-004) |
| Technique | BVA / DT-1 |
| Priority | High |
| Context | 1. Student Student A has an ACTIVE enrollment in MTH00001_01 (Tuesday 07:30–09:10, term 2026-1).<br>2. PHY00002_03 meets Tuesday 08:20–10:00 in term 2026-1 with available seats. |
| Input Data | • Overlapping section: PHY00002_03<br>• Unit boundary times: Meeting A 07:30–09:10 vs Meeting B starting at 09:09 (1-min overlap) and 09:10 (touching, no overlap). |
| Test Steps | 1. Unit check: Evaluate interval-overlap helper at 09:09 vs 09:10.<br>2. System/ API check: Sign in as Student A, preview PHY00002_03 in UI-03, and inspect the advisory response.<br>3. Click "Confirm Registration" (POST /api/registration/sections/register) and verify the action remains enabled and succeeds. |
| Expected Output | 1. Unit check: 09:09 triggers overlap, 09:10 does not overlap.<br>2. System/ API check: Preview returns CONFLICT_DETECTED naming both MTH00001_01 and PHY00002_03, rendered as an amber warning banner in UI-03 with "Confirm Registration" enabled.<br>3. Submission succeeds (202 Accepted → COMMITTED), enrolling Student A in PHY00002_03 and showing both sessions on UI-04. |
| Postconditions | Student A holds ACTIVE enrollments in both MTH00001_01 and PHY00002_03.  |

### TC-17

| Test Case | TC-17 · Verify enrollment drop releases seat after relational commit and rejects unauthorized, already-dropped, or graded drops (DT-2 R1, R3, R4, R5) |
|---|---|
| Related Use Case / Requirement | FR-08, BR-08 / UC-04 (DT-2 R1–R5, SM-01) |
| Technique | State Transition / DT-2 |
| Priority | High |
| Context | 1. Student Student A holds an ACTIVE ungraded enrollment in CSC15001_01 during an OPEN window.<br>2. Student A also has a finalized/ graded enrollment in term 2025-2, and Student Student B holds an enrollment in CSC10002_02. |
| Input Data | • Valid drop (R5): DELETE /api/registration/sections/CSC15001_01<br>• Duplicate drop (R3): second DELETE on already DROPPED enrollment<br>• Graded drop (R4): DELETE on finalized/ graded section<br>• Other student's section (R1): DELETE on CSC10002_02 |
| Test Steps | 1. Send DELETE /api/registration/sections/CSC15001_01 as Student A (R5) and poll GET /api/registration/operations/{operationId}.<br>2. Send a second DELETE for the same section (R3).<br>3. Attempt DELETE on a graded enrollment (R4) and on CSC10002_02 (R1). |
| Expected Output | 1. Valid drop returns HTTP 202 Accepted → COMMITTED (or 200 OK if synchronous), transitions registration.enrollments.status from ACTIVE to DROPPED (dropped_at set), releases the seat in Redis after relational commit (BR-08), removes Theory & Practice sessions from GET /api/academic/timetable/mine, and emits an outbox event.<br>2. Second drop returns 409 Conflict (ALREADY_DROPPED).<br>3. Graded drop returns 409 Conflict, dropping another student's enrollment returns 403 Forbidden. |
| Postconditions | Seat is freed for re-registration and historical DROPPED row is retained (SM-01).  |

### TC-19

| Test Case | TC-19 · Verify grade entry validation rejects invalid scores (>1 decimal or out of 0.0–10.0) and batches while accepting boundary values 0.0 and 10.0 (DT-3 R2) |
|---|---|
| Related Use Case / Requirement | FR-17, BR-09 / UC-08 (DT-3 R2) |
| Technique | BVA / EP / DT-3 |
| Priority | High |
| Context | 1. Lecturer GV001 is signed in and assigned to CSC10002_01 (UI-11). 2. academic.grade_sheets.status = 'DRAFT'. |
| Input Data | • Invalid scores: -0.1, 10.1, 8.25 (2 decimals, violates BR-09 1-decimal precision), NaN / non-numeric<br>• Invalid batches: scores: [], duplicate enrollment_id in one PUT /api/grades/sections/{id} request<br>• Valid boundaries: 0.0, 0.1, 9.9, 10.0 |
| Test Steps | 1. Send PUT /api/grades/sections/{id} with each invalid score (-0.1, 10.1, 8.25).<br>2. Send PUT /api/grades/sections/{id} with an empty list and with a duplicate enrollment_id.<br>3. Send PUT /api/grades/sections/{id} with boundary valid scores 0.0, 0.1, 9.9, and 10.0. |
| Expected Output | 1. Invalid scores and invalid batches return HTTP 400 Bad Request (INVALID_SCORE_PRECISION / ValidationError), and no rows in academic.student_grades are modified.<br>2. Valid 1-decimal boundary scores 0.0, 0.1, 9.9, and 10.0 are accepted (200 OK). |
| Postconditions | Only valid 1-decimal scores (0.0–10.0) are persisted, invalid batches leave existing grades unchanged.  |

### TC-20

| Test Case | TC-20 · Verify grade save fails with 403/404/409/400 when role, section, assignment, sheet status, or active enrollment rules fail (DT-3 R1, R3–R6) |
|---|---|
| Related Use Case / Requirement | FR-17, FR-03, BR-12, BR-13, BR-14 / UC-08 (DT-3 R1, R3–R6, AC-F05-03) |
| Technique | Security / DT-3 |
| Priority | High |
| Context | 1. Section CSC10002_01 is assigned to GV001 (DRAFT sheet), not GV002.<br>2. Section CSC10003_01 has academic.grade_sheets.status = 'SUBMITTED', Section CSC10001_01 has status = 'FINALIZED'. |
| Input Data | • R1: Student/ Staff calls PUT /api/grades/sections/CSC10002_01<br>• R3: GV001 calls PUT /api/grades/sections/NONEXISTENT_99<br>• R4: GV002 calls PUT /api/grades/sections/CSC10002_01<br>• R5a: GV001 edits SUBMITTED sheet CSC10003_01 (or sends stale version)<br>• R5b: GV001 edits FINALIZED sheet CSC10001_01<br>• R6: Batch with 1 valid ACTIVE + 1 DROPPED enrollment ID |
| Test Steps | 1. Execute each request R1, R3, R4, R5a, R5b, and R6 against PUT /api/grades/sections/{section_code}. |
| Expected Output | 1. R1, R4, and R5b (FINALIZED sheet) return 403 Forbidden (R5b returns "Finalized grades cannot be directly edited. Submit a Grade Rectification Request." per AC-F05-03).<br>2. R5a (SUBMITTED sheet / stale version) returns 409 Conflict.<br>3. R3 returns 404 Not Found.<br>4. R6 returns 400 Bad Request and neither score in the batch is saved (atomic rollback). |
| Postconditions | No prohibited or partial grade changes are persisted.  |

### TC-21

| Test Case | TC-21 · Verify lecturer Draft grade save succeeds for valid 1-decimal scores and avoids duplicate audit history (DT-3 R7) |
|---|---|
| Related Use Case / Requirement | FR-17, BR-09 / UC-08 (DT-3 R7) |
| Technique | Use Case / DT-3 |
| Priority | High |
| Context | 1. Lecturer GV001 is signed in and assigned to CSC10002_01 (DRAFT sheet).<br>2. Student Student A has an ACTIVE enrollment in CSC10002_01. |
| Input Data | Valid 1-decimal score: 8.5, followed by a repeat save with the identical score 8.5. |
| Test Steps | 1. As GV001, send PUT /api/grades/sections/CSC10002_01 setting Student A's score to 8.5.<br>2. Inspect academic.student_grades and academic.audit_logs.<br>3. As GV001, re-send PUT /api/grades/sections/CSC10002_01 with the unchanged score 8.5 and re-check academic.audit_logs. |
| Expected Output | 1. Step 1 returns 200 OK, stores 8.5 in academic.student_grades, and creates 1 audit entry in academic.audit_logs.<br>2. Draft scores remain hidden from official student transcripts (FINALIZED only).<br>3. Re-saving unchanged 8.5 adds no duplicate academic.audit_logs entry. |
| Postconditions | academic.student_grades stores 8.5 in DRAFT state with updated_by = GV001.  |

### TC-23

| Test Case | TC-23 · Verify primary lecturer submits completed Draft grade sheet (100% rubric weights, no missing scores) and restricts TA submission |
|---|---|
| Related Use Case / Requirement | FR-18, BR-10, BR-12, BR-14 / UC-14 (AC-F05-01, AC-F05-04, SD-04, SM-02) |
| Technique | State Transition / BVA |
| Priority | High |
| Context | 1. GV001 is assigned as PRIMARY (role = 'PRIMARY') and TA001 as TA (role = 'TA') to CSC10002_01 (DRAFT sheet, UI-11).<br>2. Components: Attendance (10%), Midterm (30%), Lab (20%), Final (40%) = 100%. |
| Input Data | • Unauthorized role: TA001 calls POST /api/grades/sections/CSC10002_01/submit<br>• Invalid rubric/ scores: weights summing to 90% or 110%, or 1 student with score = NULL<br>• Valid submission: GV001 with 100% weights and all scores populated (0.0–10.0) |
| Test Steps | 1. As TA001, send POST /api/grades/sections/CSC10002_01/submit.<br>2. As GV001, attempt submit with weights summing to 90%, then with a missing student score.<br>3. Complete all scores with 100% weights and as GV001 submit POST /api/grades/sections/CSC10002_01/submit. |
| Expected Output | 1. TA001 is rejected with 403 Forbidden ("Only the designated Primary Lecturer can submit section grade sheets", AC-F05-04).<br>2. Incomplete scores or weights ! = 100% are rejected with 422 Unprocessable Entity / 400 Bad Request (DRAFT retained).<br>3. Valid submission by GV001 transitions academic.grade_sheets.status from DRAFT to SUBMITTED, locks editing for GV001 and TA001, appends academic.audit_logs, and queues an outbox event. |
| Postconditions | Grade sheet is in SUBMITTED state awaiting Academic Affairs review.  |

### TC-24

| Test Case | TC-24 · Verify Academic Affairs finalizes Submitted grade sheet (updating official GPA/credits) or returns it to Draft for correction with mandatory comment |
|---|---|
| Related Use Case / Requirement | FR-15, FR-19, BR-11, BR-12 / UC-09, UC-15 (AC-F05-02, SD-05, SM-02, PA3 Change #10) |
| Technique | State Transition |
| Priority | High |
| Context | 1. CSC10002_01 grade sheet is SUBMITTED in academic.grade_sheets (UI-14).<br>2. Academic Affairs officer AA001 is signed in. |
| Input Data | • Return for correction: POST /api/grades/sections/CSC10002_01/return with empty comment (invalid) and "Missing lab penalty check" (valid)<br>• Finalize: POST /api/grades/sections/CSC10002_01/finalize |
| Test Steps | 1. As AA001, send POST .../ return with empty comment, then with "Missing lab penalty check".<br>2. Re-submit the sheet as GV001, then as AA001 send POST /api/grades/sections/CSC10002_01/finalize.<br>3. As Student A, query GET /api/grades/mine (UI-06). |
| Expected Output | 1. Empty return comment returns 400 Bad Request, valid return transitions SUBMITTED -> DRAFT, unlocks UI-11, and notifies GV001.<br>2. Finalize transitions SUBMITTED -> FINALIZED, publishes official grades to GET /api/grades/mine, recalculates semester/ cumulative GPA (rounded to 2 decimals per BR-11) and earned credits, and emits GradeFinalizedEvent in academic.outbox_events. |
| Postconditions | Grade sheet is FINALIZED (immutable except via academic.grade_correction_logs).  |

### TC-25

| Test Case | TC-25 · Verify document request submission validates request type and purpose length boundaries (0, 1, 1000, 1001 Unicode chars) |
|---|---|
| Related Use Case / Requirement | FR-21 / UC-10 (AC-F06-01) |
| Technique | BVA / EP |
| Priority | Medium |
| Context | 1. Student Student A is signed in (UI-07). 2. affairs.request_types is seeded with the 14 supported PA3 request types (UI-07 / PA3 Change #4). |
| Input Data | • Representative valid types (from 14 supported types): ENROLLMENT_VERIFICATION, OFFICIAL_TRANSCRIPT, MILITARY_POSTPONEMENT, TUITION_EXTENSION, invalid: "INVALID_TYPE", ""<br>• Purposes: "", " ", " cần hồ sơ ", "😀".repeat(1000), "😀".repeat(1001) |
| Test Steps | 1. Send POST /api/affairs/requests with invalid request_type_code and with empty/ whitespace purpose.<br>2. Send POST /api/affairs/requests with " cần hồ sơ ", 1000-code-point, and 1001-code-point strings. |
| Expected Output | 1. Invalid request_type_code, empty/ whitespace purpose, and 1001 code-point purpose return 400 Bad Request (ValidationError). 2. " cần hồ sơ " trims to "cần hồ sơ " and succeeds (201 Created with SUBMITTED status in affairs.student_requests and initial affairs.request_revisions + affairs.request_history), 1000 code points succeeds (201). |
| Postconditions | Invalid submissions create no rows in affairs.student_requests.  |

### TC-27

| Test Case | TC-27 · Verify staff decision approves or rejects pending request and rejects unauthorized, invalid, missing, or concurrent stale-version requests (DT-4 R1–R6) |
|---|---|
| Related Use Case / Requirement | FR-22, FR-23, BR-15 / UC-11 (DT-4 R1–R6, AC-F06-02, SM-03) |
| Technique | State Transition / DT-4 |
| Priority | High |
| Context | 1. Student Student A has submitted request &lt;requestId> (status = 'UNDER_REVIEW', version = 2 in affairs.student_requests).<br>2. Staff NV001 and NV002 are signed in (UI-13). |
| Input Data | • Valid decision (R6): status = "APPROVED", version = 2, reason = "Verified and ready for pickup."<br>• Concurrent decision (R5): NV001 and NV002 simultaneously submit PATCH /api/affairs/requests/&lt;requestId> with version = 2<br>• Negative cases: student caller (R1), invalid status/ empty reason (R2–R3), missing ID (R4). |
| Test Steps | 1. As NV001 and NV002, simultaneously send PATCH /api/affairs/requests/&lt;requestId> with version = 2 (R5, R6).<br>2. As Student A, call GET /api/affairs/requests/&lt;requestId> (UI-07).<br>3. Execute R1–R4 negative cases. |
| Expected Output | 1. Exactly one staff request succeeds (200 OK, version -> 3), transitions status to APPROVED, and appends affairs.request_history + affairs.outbox_events, Student A sees APPROVED with staff comment.<br>2. The concurrent/ stale-version request (R5) returns 409 Conflict, preserving the first decision.<br>3. R1 returns 403, R2–R3 return 400, R4 returns 404. |
| Postconditions | Request is in APPROVED state with immutable affairs.request_history (BR-15).  |

### TC-34

| Test Case | TC-34 · Verify portal UI renders without horizontal overflow across 375px, 768px, and 1280px+ viewports and meets WCAG 2.1 AA |
|---|---|
| Related Use Case / Requirement | NFR-08, NFR-10 |
| Technique | BVA / Visual |
| Priority | Medium |
| Context | 1. Target production/ staging UI is deployed (UI-01–UI-18). |
| Input Data | Viewports: 375 × 812 (Mobile), 768 × 1024 (Tablet), 1280 × 800 (Desktop) |
| Test Steps | 1. Open key screens (UI-01, UI-03, UI-04, UI-06, UI-07, UI-11) at 375px, 768px, and 1280px.<br>2. Check document.documentElement.scrollWidth &lt;= window.innerWidth.<br>3. Run Axe-core / Lighthouse Accessibility audit and keyboard-only navigation check. |
| Expected Output | 1. 0 horizontal scrollbars or broken layouts across all three breakpoints (NFR-08).<br>2. Contrast >= 4.5:1, 100% keyboard operability, and Lighthouse Accessibility >= 95/100 (NFR-10). |
| Postconditions | None (read-only UI verification).  |

### TC-35

| Test Case | TC-35 · Verify enrollment persistence rolls back cleanly on outbox failure and retries relay delivery without partial or duplicate records |
|---|---|
| Related Use Case / Requirement | NFR-11 |
| Technique | Error Guessing / Integration |
| Priority | High |
| Context | 1. PostgreSQL test database is migrated and seeded with a section having max_capacity = 1. 2. notification-worker / outbox relay is configured with a mock Redis Streams publisher that fails on the first flush attempt. |
| Input Data | • Simulated outbox constraint failure on registration.outbox_events during section registration.<br>• Simulated transient Redis outage during stream relay flush followed by retry. |
| Test Steps | 1. Inject a registration.outbox_events insert failure and execute registration (POST /api/registration/sections/register).<br>2. Remove the constraint, execute registration then drop (DELETE /api/registration/sections/{id}).<br>3. Run the relay flush while Redis returns an error, then retry after recovery. |
| Expected Output | 1. Failed outbox insert rolls back the registration.enrollments transaction so the seat remains available (retry succeeds).<br>2. Failed relay flush publishes 0 events and preserves registration.outbox_events rows, retry publishes both events (ADD, DROP) with identical payloads and event IDs. |
| Postconditions | Zero partial/ lost enrollments and consistent event delivery. |

## Must-have traceability

PA04 §5 lists 19 Must-have functional requirements. TC-30 and TC-31 additionally cover FR-27 (Should). NFR-13 is a CI gate without a numbered case.

| Requirement | Planned cases | Covered by design? |
|---|---|---|
| FR-01 | TC-01, TC-02, TC-03, TC-04, TC-05, TC-40 | Yes |
| FR-03 | TC-06, TC-10, TC-20 | Yes |
| FR-04 | TC-07 | Yes |
| FR-06 | TC-08, TC-41 | Yes |
| FR-07 | TC-09, TC-10, TC-11, TC-12, TC-13, TC-14, TC-15, TC-41 | Yes |
| FR-08 | TC-12, TC-17 | Yes |
| FR-09 | TC-16 | Yes |
| FR-13 | TC-18 | Yes |
| FR-15 | TC-22, TC-24 | Yes |
| FR-17 | TC-19, TC-20, TC-21 | Yes |
| FR-18 | TC-23 | Yes |
| FR-19 | TC-24 | Yes |
| FR-21 | TC-25 | Yes |
| FR-22 | TC-27, TC-42 | Yes |
| FR-23 | TC-26, TC-27, TC-42 | Yes |
| FR-25 | TC-28 | Yes |
| FR-26 | TC-29 | Yes |
| FR-28 | TC-32 | Yes |
| FR-29 | TC-33 | Yes |
| NFR-01, NFR-02, NFR-03 | TC-36 | Yes |
| NFR-04 | TC-15 | Yes |
| NFR-05 | TC-38 | Yes |
| NFR-06 | TC-43 | Yes |
| NFR-07 | TC-06 | Yes |
| NFR-08, NFR-10 | TC-34 | Yes |
| NFR-09 | TC-44 | Yes |
| NFR-11 | TC-35 | Yes |
| NFR-12 | TC-45 | Yes |
| NFR-13 | None | No |
| NFR-14 | TC-39 | Yes |
| NFR-15 | TC-37 | Yes |
