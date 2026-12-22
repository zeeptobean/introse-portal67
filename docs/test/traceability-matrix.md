# PA04 traceability and manual review

Source: [PA04 catalog](https://github.com/zeeptobean/introse-portal67/blob/dea1e28/docs/test/test-cases.md). Suites provide candidate evidence, not a verdict for each row. Validate every expected outcome against the case, including manual checks.

| ID | Requirement | Evidence sources | Verify |
| --- | --- | --- | --- |
| TC-01 | FR-01 / UC-01 | go, api, browser | sign-in succeeds when valid institutional credentials (MSSV/MSCB) and active account are provided (DT-5 R5, Student/ Lecturer/ Staff) |
| TC-02 | FR-01 / UC-01 | go, api | sign-in normalizes institutional identifier / email case and outer whitespace when entered |
| TC-03 | FR-01 / UC-01 | go | sign-in is rate-limited when attempts exceed 5 per identifier or 30 per IP within 15 minutes (DT-5 R1) |
| TC-04 | FR-01 / UC-01 | go, api | sign-in returns identical 401 message when identifier is unknown or password is wrong (DT-5 R2, R3) |
| TC-05 | FR-01 / UC-01 | go | sign-in fails with 403 when user account is inactive (DT-5 R4) |
| TC-06 | FR-03, NFR-07 / UC-01 | go, api | access control enforces role and ownership across student, lecturer, staff, and unauthenticated requests (DT-7 R1–R10) |
| TC-07 | FR-04 / UC-13 | api, browser, frontend | student dashboard aggregates daily schedule, GPA, earned credits, pending requests, and announcements when loaded |
| TC-08 | FR-06 / UC-02 | go, api | section catalog search and filtering display eligible offerings and meeting details when term is selected |
| TC-09 | FR-07, BR-07 / UC-03 | go, frontend | section registration succeeds when seat is free, window is open, and no conflict exists (DT-1 R8, integrated Theory + Practice) |
| TC-10 | FR-07, FR-03 / UC-03 | go, api | section registration fails with 403 when caller is non-student or inactive student (DT-1 R1) |
| TC-11 | FR-07 / UC-03 | go, api | section registration fails with 404 when target section does not exist (DT-1 R2) |
| TC-12 | FR-07, FR-08, BR-01 / UC-03, UC-04 | go | registration and drop fail at window and drop_deadline boundaries before opening and at/after closing (DT-1 R3, DT-2 R2) |
| TC-13 | FR-07, BR-02 / UC-03 | go | section registration fails with 409 when student is already enrolled in the same section or course (DT-1 R4, R5) |
| TC-14 | FR-07, BR-04 / UC-03 | go | section registration fails with 409 when section capacity is full (DT-1 R6, 39/40 vs 40/40 and 0/1 vs 1/1) |
| TC-15 | FR-07, NFR-04 / UC-03 | go | concurrent registration prevents over-allocation when 1 or 0 seats remain under 1, 2 and 50 simultaneous requests |
| TC-16 | FR-09, BR-03 / UC-03 | go, frontend | section registration detects timetable overlap and displays non-blocking CONFLICT_DETECTED amber advisory while permitting submission (BR-03, ADR-004, 09:09 vs 09:10) |
| TC-17 | FR-08, BR-08 / UC-04 | go | enrollment drop releases seat after relational commit and rejects unauthorized, already-dropped, or graded drops (DT-2 R1, R3, R4, R5) |
| TC-18 | FR-13, BR-07 / UC-05 | go, browser, frontend | weekly timetable displays enrolled Theory and Practice meetings and marks overlapping sessions |
| TC-19 | FR-17, BR-09 / UC-08 | go, grades, frontend | grade entry validation rejects invalid scores (>1 decimal or out of 0.0–10.0) and batches while accepting boundary values 0.0 and 10.0 (DT-3 R2) |
| TC-20 | FR-17, FR-03, BR-12, BR-13, BR-14 / UC-08 | go | grade save fails with 403/404/409/400 when role, section, assignment, sheet status, or active enrollment rules fail (DT-3 R1, R3–R6) |
| TC-21 | FR-17, BR-09 / UC-08 | go | lecturer Draft grade save succeeds for valid 1-decimal scores and avoids duplicate audit history (DT-3 R7) |
| TC-22 | FR-15, BR-11 / UC-09 | go, api, frontend | letter-grade conversion and GPA calculation handle boundary scores, rounding, retaken courses, and zero graded credits |
| TC-23 | FR-18, BR-10, BR-12, BR-14 / UC-14 | go, grades, frontend | primary lecturer submits completed Draft grade sheet (100% rubric weights, no missing scores) and restricts TA submission |
| TC-24 | FR-15, FR-19, BR-11, BR-12 / UC-09, UC-15 | go, frontend | Academic Affairs finalizes Submitted grade sheet (updating official GPA/ credits) or returns it to Draft for correction with mandatory comment |
| TC-25 | FR-21 / UC-10 | go, frontend | document request submission validates request type and purpose length boundaries (0, 1, 1000, 1001 Unicode chars) |
| TC-26 | FR-23 / UC-10 | go, api, browser | student tracks submitted document request status and history in My Requests |
| TC-27 | FR-22, FR-23, BR-15 / UC-11 | go, api | staff decision approves or rejects pending request and rejects unauthorized, invalid, missing, or concurrent stale-version requests (DT-4 R1–R6) |
| TC-28 | FR-25 / UC-16 | go, frontend | term registration window setup rejects invalid opens_at, drop_deadline, and closes_at boundary dates |
| TC-29 | FR-26 / UC-12 | go, frontend | course and section setup validates credits, capacity, weekday (2–8), meeting times, and capacity reduction below active count |
| TC-30 | FR-27 / UC-06, UC-07 | go, api | tuition charge and payment validation reject out-of-range VND amounts, future dates (> +60s), invalid description lengths (>200 chars), and check 5 balance statuses |
| TC-31 | FR-27 / UC-07 | go, api | staff payment voiding and replacement (replaces_payment_id) handle role, missing fields, voided payment, and 5 term balance statuses (DT-6 R1–R7) |
| TC-32 | FR-28 / UC-18 | go, api | lifecycle events dispatch asynchronous in-app notifications via Redis Streams consumer |
| TC-33 | FR-29 / UC-17 | go, api, browser | staff announcement broadcast publishes markdown announcement to intended audience dashboards |
| TC-34 | NFR-08, NFR-10 | browser | portal UI renders without horizontal overflow across 375px, 768px, and 1280px+ viewports and meets WCAG 2.1 AA |
| TC-35 | NFR-11 | go | enrollment persistence rolls back cleanly on outbox failure and retries relay delivery without partial or duplicate records |
| TC-36 | NFR-01, NFR-02, NFR-03 | performance | read and concurrent registration endpoints meet p95 latency and throughput targets under k6 load |
| TC-37 | NFR-15 | performance | flash-crowd registration CPU saturation causes 0% cascade failure on grade and affairs endpoints |
| TC-38 | NFR-05 | go | stored user passwords are hashed using Argon2id (64 MB, 3 iterations, 2 threads) |
| TC-39 | NFR-14 | startup | clean Docker Compose multi-service startup reaches healthy operational state within 60s |
| TC-40 | FR-01, BR-20 / UC-01 | manual | sign-in succeeds via institutional OAuth/ SSO callback for pre-provisioned account and rejects unprovisioned identity |
| TC-41 | FR-06, FR-07, BR-06 / UC-03 | go | registration rejects Standard student enrolling in Project-based section with 403 Forbidden (BR-06, ADR-008) |
| TC-42 | FR-22, FR-23, BR-15, BR-16 / UC-10, UC-11 | go, api | administrative request clarification (REQUIRES_INFORMATION -> SUBMITTED) preserves history and approved fulfillment transitions to COMPLETED |
| TC-43 | NFR-06 | go | JWT Access Token is rejected (401) after 901s (> 15 min) and Refresh Token expires after > 7 days |
| TC-44 | NFR-09 | lighthouse | production frontend gzipped JS+CSS bundle is &lt;= 450 KB and Lighthouse 4G FCP is &lt;= 1.5s |
| TC-45 | NFR-12 | performance | / health endpoint on all 5 Go microservices returns HTTP 200 in &lt;= 50 ms |
