# Portal67 test cases by level (PA4)

**Status:** Planned. These are specifications, not execution results.<br>
**Sources:** [PA2](../../pa/PA2/T02-PA2.pdf), [PA3](../../pa/PA3/T02-PA3.pdf), [test scenarios](test-scenarios.md), [cross-level cases](test-cases.md).

The UT, IT, ST and AT identifiers supplement PA04. Only TC identifiers come from its catalog. The IDs in this document identify the level and test boundary: `UT` tests one function with dependencies controlled; `IT` tests real component boundaries; `ST` tests the deployed portal; `AT` checks a PA2 business outcome with the BA. The earlier `TC` catalog mixes these concerns and remains the link from alternative flows. All cases use the two-column course format. Actual results are recorded in PA5.

## Unit test cases

Developers run these against isolated Go domain functions or frontend component logic. Replace clocks, repositories, and external services with controlled fakes where needed.

### UT-01 — Reject invalid grade scores

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-01: Validate a component score |
| Related Use Case / Requirement | UC-08; FR-17; TC-19–21 |
| Context | Grades domain validation with a Draft sheet. |
| Method | `ValidateScore(value)` or the implemented equivalent. |
| Input Data | `0.0`, `10.0`, `-0.1`, `10.1`, `7.25`; rubric precision: one decimal place. |
| Expected Output | Bounds `0.0` and `10.0` pass. Negative, above-10, and over-precision values fail; stored score remains unchanged. |
| Test Steps | 1. Call the validator for each value.<br>2. Assert acceptance or error for each partition.<br>3. Confirm the fake repository has no write on failure. |

### UT-02 — Detect timetable overlap without blocking

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-02: Compare meeting intervals |
| Related Use Case / Requirement | UC-03; FR-09; TC-16 |
| Context | Registration domain with a student meeting already scheduled. |
| Method | `DetectOverlap(existing, candidate)` or equivalent. |
| Input Data | Candidate starts before existing ends; starts exactly at end; has identical times; paired Theory/Practice meetings. |
| Expected Output | Overlap and identical intervals return `CONFLICT_DETECTED`; adjacent intervals do not. The decision remains advisory. |
| Test Steps | 1. Pass each interval pair to the function.<br>2. Assert the warning flag and affected meetings.<br>3. Assert that the result itself does not reject enrollment. |

### UT-03 — Apply registration eligibility rules

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-03: Decide if enrollment is allowed |
| Related Use Case / Requirement | UC-03, UC-16; FR-07, FR-25; TC-12–14, TC-41 |
| Context | Registration policy with clock and seat count controlled. |
| Method | `CheckEnrollment(student, section, window, now)` or equivalent. |
| Input Data | Open/closed window; matching/wrong cohort; remaining seats `0`/`1`; duplicate root course yes/no. |
| Expected Output | Only an eligible student in an open window with a free seat and no duplicate passes. Each rejection identifies its rule. |
| Test Steps | 1. Run a decision-table row for each rule and one valid combination.<br>2. Assert allow/reject and reason.<br>3. Assert no reservation call on a rejected row. |

### UT-04 — Submit a complete grade sheet

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-04: Validate Draft-to-Submitted transition |
| Related Use Case / Requirement | UC-14; FR-18; TC-23 |
| Context | Grade-sheet state machine with primary assignment in a fake repository. |
| Method | `SubmitSheet(sheet, actor)` or equivalent. |
| Input Data | Complete and incomplete scores; active weights totaling 100% or 99%; primary and non-primary lecturer. |
| Expected Output | Only the complete 100% sheet submitted by the Primary Lecturer changes to Submitted. Other inputs leave Draft intact. |
| Test Steps | 1. Submit each input combination.<br>2. Assert status and error reason.<br>3. Confirm no partial lock or audit write on rejection. |

### UT-05 — Calculate finalized GPA and credits

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-05: Calculate credit-weighted GPA |
| Related Use Case / Requirement | UC-09, UC-15; FR-15, FR-19; TC-22, TC-24 |
| Context | Grades calculation with finalized terms and a retaken course. |
| Method | `CalculateGPA(finalizedGrades)` or equivalent. |
| Input Data | Known 4-point grades, credits, a retake with higher grade, and a rounding boundary. |
| Expected Output | Semester and cumulative GPA use PA2 credit weighting and retake rule; output rounds to two decimals and credits are not double-counted. |
| Test Steps | 1. Compute expected value by hand from the seed fixture.<br>2. Call the calculator.<br>3. Assert GPA and accumulated credits exactly. |

### UT-06 — Enforce request state transitions

| Field | Specification |
| --- | --- |
| Unit Test Case | UT-06: Validate request decision |
| Related Use Case / Requirement | UC-10, UC-11; FR-22, FR-23; TC-26–27, TC-42 |
| Context | Administrative request state machine with current version supplied. |
| Method | `ApplyRequestDecision(request, decision, actor)` or equivalent. |
| Input Data | Submitted, Under_Review, Requires_Information, Approved, Rejected; valid and stale versions. |
| Expected Output | Permitted transitions produce one new state and audit entry. Terminal or stale transitions are rejected without changing history. |
| Test Steps | 1. Exercise each permitted transition and selected invalid transitions.<br>2. Assert state, actor/time audit details, and error reason.<br>3. Confirm unchanged history after rejection. |

## Integration test cases

Run these with the actual service boundary and real test PostgreSQL/Redis containers. Use synthetic fixtures and reset both stores between independent cases.

### IT-01 — Claim the final seat atomically

| Field | Specification |
| --- | --- |
| Test Case | IT-01: Concurrent seat reservation |
| Related Use Case / Requirement | UC-03; FR-07; NFR-04; TC-15 |
| Context | Registration API, Redis Lua, persistence worker, and PostgreSQL. |
| Input Data | One remaining seat; 50 distinct eligible accounts; open window. |
| Expected Output | Exactly one committed enrollment, no negative seat count, and no Theory/Practice partial enrollment. |
| Test Steps | 1. Reset stores and seed one seat.<br>2. Send 50 concurrent register requests.<br>3. Wait for persistence and compare API responses, Redis count, and database rows. |

### IT-02 — Recover a failed enrollment write

| Field | Specification |
| --- | --- |
| Test Case | IT-02: Compensate after persistence failure |
| Related Use Case / Requirement | UC-03; FR-07; TC-35 |
| Context | Registration service, Redis reservation, and PostgreSQL persistence. |
| Input Data | Eligible registration; injected outbox insert failure after the seat claim. |
| Expected Output | Request reports the authoritative outcome; the seat is restored or reconciled, with no committed half-enrollment. |
| Test Steps | 1. Seed a section and inject the write failure.<br>2. Submit registration.<br>3. Allow compensation/reconciliation and inspect both stores. |

### IT-03 — Release seat and meetings on drop

| Field | Specification |
| --- | --- |
| Test Case | IT-03: Commit a section drop |
| Related Use Case / Requirement | UC-04; FR-08; TC-17 |
| Context | Drop API, Redis, enrollment repository, and timetable projection. |
| Input Data | Owned lab-linked enrollment in an allowed drop window. |
| Expected Output | One seat is released, the enrollment is removed, and both meetings disappear; retry does not release a second seat. |
| Test Steps | 1. Record starting counts and timetable.<br>2. Drop the section and retry the same request.<br>3. Compare Redis, PostgreSQL, and timetable state. |

### IT-04 — Reject cross-role and cross-owner API access

| Field | Specification |
| --- | --- |
| Test Case | IT-04: Enforce authorization at API boundary |
| Related Use Case / Requirement | UC-01; FR-03; TC-06 |
| Context | Nginx, auth tokens, and protected service routes. |
| Input Data | Student A/B records, lecturer token, staff-only mutation route. |
| Expected Output | Wrong-role and cross-owner calls return HTTP 403 with no private record; authorized calls succeed. |
| Test Steps | 1. Obtain tokens for each role.<br>2. Call authorized and forbidden routes with the same IDs.<br>3. Inspect status, response body, and unchanged data. |

### IT-05 — Finalize grades across storage and notifications

| Field | Specification |
| --- | --- |
| Test Case | IT-05: Finalize one submitted sheet |
| Related Use Case / Requirement | UC-15, UC-18; FR-19, FR-28; TC-22, TC-24, TC-32 |
| Context | Grades service, PostgreSQL, event stream, and worker. |
| Input Data | Complete Submitted sheet with known GPA fixture. |
| Expected Output | Finalized grade, GPA/credits, audit entry, and notification refer to the same committed decision; retry does not duplicate it. |
| Test Steps | 1. Finalize through the API.<br>2. Inspect persisted grades and calculated totals.<br>3. Check notification and repeat the request to assess idempotence. |

### IT-06 — Preserve request history through staff review

| Field | Specification |
| --- | --- |
| Test Case | IT-06: Commit request decision and event |
| Related Use Case / Requirement | UC-10, UC-11, UC-18; FR-21–23, FR-28; TC-25, TC-26–27, TC-42, TC-32 |
| Context | Affairs service, attachment references, audit storage, and worker. |
| Input Data | Submitted request and authorized reviewer; stale second decision. |
| Expected Output | One valid decision updates state/history and queues a notification. The stale decision leaves state and history unchanged. |
| Test Steps | 1. Create the request through the API.<br>2. Apply a staff decision and inspect record, history, and event.<br>3. Submit the stale decision and compare state. |

## System test cases

Run these through the deployed browser UI with the PA3 Docker Compose stack. The TC catalog holds more edge cases for each flow.

### ST-01 — Sign in and use role dashboard

| Field | Specification |
| --- | --- |
| Test Case | ST-01: Enter Portal67 as each role |
| Related Use Case / Requirement | UC-01, UC-13; FR-01, FR-03, FR-04; TS-01 |
| Context | Current Chrome and Edge, seeded Student/Lecturer/Staff accounts. |
| Input Data | Valid accounts, wrong password, disabled account. |
| Expected Output | Each valid user reaches their role dashboard; invalid sign-in fails and role-restricted screens stay inaccessible. |
| Test Steps | 1. Sign in as each role.<br>2. Open dashboard links and compare visible data.<br>3. Repeat with invalid accounts and a restricted URL. |

### ST-02 — Browse, register, and drop a section

| Field | Specification |
| --- | --- |
| Test Case | ST-02: Complete student registration journey |
| Related Use Case / Requirement | UC-02–05; FR-06–09, FR-13; TS-02 |
| Context | Eligible student, open window, lab-linked section. |
| Input Data | Section with spare seat, overlapping alternative, closed-window variant. |
| Expected Output | Correct catalog, both timetable meetings after registration, advisory on overlap, and removal after a valid drop. Invalid variants show a reason and make no change. |
| Test Steps | 1. Filter the catalog and inspect section details.<br>2. Register and check timetable.<br>3. Try overlap and invalid variants after reset.<br>4. Drop the valid enrollment. |

### ST-03 — Enter and publish grades

| Field | Specification |
| --- | --- |
| Test Case | ST-03: Complete official grade journey |
| Related Use Case / Requirement | UC-08–09, UC-14–15; FR-15, FR-17–19; TS-04 |
| Context | Primary Lecturer, Academic Affairs, and Student in browser. |
| Input Data | Draft rubric and known student scores. |
| Expected Output | Lecturer saves and submits a complete sheet; staff finalizes it; student sees official breakdown and GPA. Unauthorized actions are blocked. |
| Test Steps | 1. Enter scores and submit as Primary Lecturer.<br>2. Finalize as staff.<br>3. Open student report and compare expected totals.<br>4. Try role-denied actions separately. |

### ST-04 — Submit and review a document request

| Field | Specification |
| --- | --- |
| Test Case | ST-04: Complete administrative request journey |
| Related Use Case / Requirement | UC-10–11; FR-21–23; TS-05 |
| Context | Student and staff browser sessions. |
| Input Data | Valid synthetic attachment, missing-field variant, three decision outcomes. |
| Expected Output | Valid request receives tracking ID and history; staff decision appears to student with feedback. Invalid submission creates no request. |
| Test Steps | 1. Submit as student and note ID.<br>2. Review as staff.<br>3. Reopen status/history as student.<br>4. Run alternative outcomes after reset. |

### ST-05 — Configure section and registration window

| Field | Specification |
| --- | --- |
| Test Case | ST-05: Administer catalog and window |
| Related Use Case / Requirement | UC-12, UC-16; FR-25–26; TS-06 |
| Context | Staff and two student cohorts in browser. |
| Input Data | Valid section, invalid room/time variant, track-specific window. |
| Expected Output | Valid settings persist; eligible students see/open the section, other cohorts cannot register, and closing the window stops new registration. |
| Test Steps | 1. Save section and window as staff.<br>2. Browse and register as each cohort.<br>3. Close window and retry.<br>4. Attempt invalid configuration separately. |

### ST-06 — Receive announcements and notifications

| Field | Specification |
| --- | --- |
| Test Case | ST-06: Show audience-scoped messages |
| Related Use Case / Requirement | UC-17–18; FR-28–29; TS-07 |
| Context | Staff publisher, users inside and outside selected audience. |
| Input Data | Program announcement; grade/request/window lifecycle events. |
| Expected Output | Only intended users see the announcement and their notifications; links open authorized records. |
| Test Steps | 1. Publish announcement and compare dashboards.<br>2. Trigger each lifecycle event.<br>3. Open inboxes and linked records as recipients. |

## Acceptance test cases

TS-01, TS-02, and TS-04–TS-07 are **candidate acceptance scenarios** because they describe user goals. They become acceptance evidence when the BA reviews the outcome against PA2 acceptance criteria on the agreed build. TS-03 is primarily an integration/concurrency scenario; TS-08 concerns non-functional measurements. PA04 assigns TC-15 to concurrency and TC-34–39 and TC-43–45 to other non-functional checks. System, integration, and unit results support the acceptance decisions below.

### AT-01 — Student can register and see the result

| Field | Specification |
| --- | --- |
| Test Case | AT-01: Register and view integrated timetable |
| Related Use Case / Requirement | UC-02–05; FR-06–09, FR-13; TS-02; TC-08–14, TC-16–18, TC-41 |
| Context | BA observes a seeded student account in the deployed prototype. |
| Input Data | Open window, eligible lab-linked section, overlapping alternative. |
| Expected Output | Student finds an eligible section, registers both meetings, sees any overlap warning, and can drop within the allowed window. |
| Test Steps | 1. Student performs the journey without API setup steps.<br>2. BA compares visible outcome with PA2 acceptance criteria.<br>3. Record acceptance or deviation. |

### AT-02 — Staff publish grades that students can view

| Field | Specification |
| --- | --- |
| Test Case | AT-02: Publish official grades |
| Related Use Case / Requirement | UC-08–09, UC-14–15; FR-15, FR-17–19; TS-04; TC-19–21, TC-23, TC-22, TC-24 |
| Context | BA observes Lecturer, Academic Affairs, and Student sessions. |
| Input Data | Complete grade sheet with known expected GPA. |
| Expected Output | Primary Lecturer submits, staff finalizes, and student sees the official grade/GPA with the correct role restrictions. |
| Test Steps | 1. Complete the grade journey across roles.<br>2. Compare the report with known expected totals.<br>3. Record BA decision and evidence. |

### AT-03 — Student can track an administrative request

| Field | Specification |
| --- | --- |
| Test Case | AT-03: Submit and receive a request decision |
| Related Use Case / Requirement | UC-10–11; FR-21–23; TS-05; TC-25, TC-26–27, TC-42 |
| Context | BA observes Student and Academic Affairs sessions. |
| Input Data | Valid request and synthetic attachment. |
| Expected Output | Student receives a tracking ID, staff makes a permitted decision, and student sees status, feedback, and history. |
| Test Steps | 1. Student submits the request.<br>2. Staff reviews it.<br>3. Student checks the result; BA records acceptance or deviation. |

### AT-04 — Users receive the right information

| Field | Specification |
| --- | --- |
| Test Case | AT-04: Audience-scoped announcement and notification |
| Related Use Case / Requirement | UC-13, UC-17–18; FR-04, FR-28–29; TS-07; TC-07, TC-32, TC-33 |
| Context | BA observes staff publisher and users in different audiences. |
| Input Data | One program announcement and one committed lifecycle event. |
| Expected Output | Target audience sees the announcement and notification; other users do not receive private or irrelevant content. |
| Test Steps | 1. Staff publishes and triggers the event.<br>2. Compare target and non-target dashboards/inboxes.<br>3. Record acceptance or deviation. |

### AT-05 — Users see only their authorized portal information

| Field | Specification |
| --- | --- |
| Test Case | AT-05: Sign in and open role dashboard |
| Related Use Case / Requirement | UC-01, UC-13; FR-01, FR-03, FR-04; TS-01; TC-01–05, TC-40, TC-06, TC-07 |
| Context | BA observes seeded Student, Lecturer, and Academic Affairs accounts. |
| Input Data | Valid accounts and another student's private record ID. |
| Expected Output | Each role reaches its dashboard and cannot view or change another role's or student's protected records. |
| Test Steps | 1. Sign in as each role and inspect the dashboard.<br>2. Attempt a restricted record or action.<br>3. BA records acceptance or deviation. |

### AT-06 — Staff can manage sections and registration windows

| Field | Specification |
| --- | --- |
| Test Case | AT-06: Configure catalog and registration period |
| Related Use Case / Requirement | UC-12, UC-16; FR-25–26; TS-06; TC-28, TC-29 |
| Context | BA observes staff and two different student cohorts. |
| Input Data | Valid section with paired meetings and one track/cohort-specific window. |
| Expected Output | Staff configuration is saved; only eligible students can register while their window is open. |
| Test Steps | 1. Staff configures the section and opens the window.<br>2. Compare the two cohorts' catalog and registration results.<br>3. Close the window and record BA decision. |
