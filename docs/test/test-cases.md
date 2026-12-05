# Portal67 test cases (PA4)

**Status:** Planned, not executed. Actual results, evidence, and defects are recorded in PA5.<br>
**Sources:** [PA2 requirements](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf), [test plan](test-plan.md), [test scenarios](test-scenarios.md), [cases by level](test-level-cases.md).

Use a fresh seeded environment unless a case states otherwise. Each detailed case below follows the two-column format used in the course examples. The tester records the exact account, section or request ID, build, and time during execution. “Authorized” means the operation uses the role and ownership specified in PA2.

| ID | Case and expected result | Requirements | Priority |
| --- | --- | --- | --- |
| TC-01 | Sign in with a pre-provisioned account; receive a valid role-scoped session. Invalid or disabled credentials are rejected. | FR-01; UC-01 | P1 |
| TC-02 | Call protected APIs with the wrong role or another user's record ID; access is denied with HTTP 403 and private data is not returned. | FR-03; UC-01 | P1 |
| TC-03 | Open the student dashboard; current timetable, finalized GPA/credits, pending requests, and visible announcements match seeded records. | FR-04; UC-13 | P1 |
| TC-04 | Browse and filter sections; Standard and Project-based students see only their eligible catalog partition and correct Theory/Practice details. | FR-06; UC-02 | P1 |
| TC-05 | Register for an eligible open section with a lab; one enrollment and both meetings appear, and one seat is claimed. | FR-07; UC-03 | P1 |
| TC-06 | Reject registration outside the window, for an ineligible cohort, for a duplicate course, or when no seat remains; no partial enrollment or seat claim remains. | FR-07, FR-25; UC-03, UC-16 | P1 |
| TC-07 | Warn about an overlapping section, then allow explicit continuation; the overlap is shown in the timetable. Adjacent meetings produce no overlap warning. | FR-09; UC-03 | P1 |
| TC-08 | Have 50 clients claim the final seat at once; exactly one enrollment commits and capacity is never exceeded. | FR-07; NFR-04; UC-03 | P1 |
| TC-09 | Drop an owned enrollment within the allowed window; both meetings disappear and exactly one seat is released. Reject an out-of-window or unowned drop. | FR-08; UC-04 | P1 |
| TC-10 | View the weekly timetable for the selected semester/week; section, room, campus, instructor, and Theory/Practice meetings match enrollment records. | FR-13; UC-05 | P1 |
| TC-11 | Enter valid component scores as an assigned lecturer; reject out-of-range, over-precision, or unauthorized edits without changing saved scores. | FR-17; UC-08 | P1 |
| TC-12 | Submit a complete Draft grade sheet as Primary Lecturer; status becomes Submitted and later edits are blocked. Reject submission by a non-primary lecturer or with missing scores/invalid weights. | FR-18; UC-14 | P1 |
| TC-13 | Finalize a Submitted sheet as Academic Affairs staff; students see official grades and recalculated credits/GPA. Reject a stale or unauthorized finalization. | FR-15, FR-19; UC-09, UC-15 | P1 |
| TC-14 | Submit a valid administrative request with attachments; one request ID, Submitted status, and initial audit entry are stored. Invalid input leaves no partial request. | FR-21, FR-23; UC-10 | P1 |
| TC-15 | Review a request as authorized staff; approval, rejection, or request for information follows the permitted state path, and the student sees status/history. Reject a stale decision. | FR-22, FR-23; UC-11 | P1 |
| TC-16 | Configure and open/close a registration window for one track and cohort; only that audience can register while it is open. | FR-25; UC-16 | P1 |
| TC-17 | Save a section with valid paired meetings, room, campus, capacity, and teaching assignment; reject invalid references or schedule data without changing the prior configuration. | FR-26; UC-12 | P1 |
| TC-18 | Finalize grades, change a request status, and open a window; the correct audience receives one in-app notification linked to an authorized record. Business commits remain valid if the worker is delayed. | FR-28; UC-18 | P1 |
| TC-19 | Publish an announcement as authorized staff to a chosen audience; only that audience sees it. Reject unauthorized publication. | FR-29; UC-17 | P1 |
| TC-20 | Check non-functional thresholds: latency/throughput, token and password controls, responsive/accessibility behavior, durability, coverage, startup, and service isolation. Run each NFR with its PA2 workload and record separate measured evidence. | NFR-01–15 | P1 |

## Case specifications

### TC-01 — Sign in and reject invalid credentials

| Field | Specification |
| --- | --- |
| Test Case | TC-01: Sign in and reject invalid credentials |
| Related Use Case / Requirement | FR-01; UC-01 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Active Student, Lecturer, and Academic Affairs accounts; disabled account; wrong password. |
| Expected Output | Active accounts reach only their role dashboard and receive a valid session; invalid/disabled attempts issue no usable token. Check PA2 token-lifetime requirements separately under TC-20. |
| Test Steps | 1. Sign in with each active account and inspect the returned role/dashboard.<br>2. Repeat with the wrong password and disabled account. |
| Priority | P1 |

### TC-02 — Enforce backend role and ownership

| Field | Specification |
| --- | --- |
| Test Case | TC-02: Enforce backend role and ownership |
| Related Use Case / Requirement | FR-03; UC-01 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Student A and B, one lecturer, one staff account, a record owned by B. |
| Expected Output | The backend denies cross-owner and wrong-role requests with HTTP 403, without record content. The unauthenticated request is denied without a protected payload. |
| Test Steps | 1. As A, request B's record by ID; as the lecturer, call a staff-only mutation; repeat with no token. |
| Priority | P1 |

### TC-03 — Show the student dashboard

| Field | Specification |
| --- | --- |
| Test Case | TC-03: Show the student dashboard |
| Related Use Case / Requirement | FR-04; UC-13 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | One student with a class today, finalized grades, a pending request, and a visible announcement. |
| Expected Output | Timetable, GPA, credits, request status, and announcement agree with the source; links open only authorized detail views. |
| Test Steps | 1. Sign in and open the dashboard; compare each tile to the seeded source records. |
| Priority | P1 |

### TC-04 — Partition and filter the catalog

| Field | Specification |
| --- | --- |
| Test Case | TC-04: Partition and filter the catalog |
| Related Use Case / Requirement | FR-06; UC-02 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Standard and Project-based students; sections for both tracks and campuses CS1/CS2. |
| Expected Output | Results stay within the student's eligible partition, filters return matching sections, and paired meeting details are shown together. |
| Test Steps | 1. Browse as each student; apply track, department, and campus filters; inspect a section with Theory and Practice meetings. |
| Priority | P1 |

### TC-05 — Register for an integrated section

| Field | Specification |
| --- | --- |
| Test Case | TC-05: Register for an integrated section |
| Related Use Case / Requirement | FR-07; UC-03 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Eligible student, open window, lab-linked section with two seats. |
| Expected Output | Exactly one enrollment is committed, one seat is used, and both Theory and Practice meetings appear. |
| Test Steps | 1. Note seat count; register once; inspect enrollment, timetable, Redis counter, and committed database record. |
| Priority | P1 |

### TC-06 — Reject invalid registration

| Field | Specification |
| --- | --- |
| Test Case | TC-06: Reject invalid registration |
| Related Use Case / Requirement | FR-07, FR-25; UC-03, UC-16 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Closed window, wrong cohort, full section, and a course already held by the student. |
| Expected Output | Each attempt gives a specific rejection. Enrollment records and seat counts are unchanged; no single Theory or Practice meeting is added alone. |
| Test Steps | 1. Attempt registration for each condition, resetting to the baseline between attempts. |
| Priority | P1 |

### TC-07 — Advise on timetable conflicts

| Field | Specification |
| --- | --- |
| Test Case | TC-07: Advise on timetable conflicts |
| Related Use Case / Requirement | FR-09; UC-03 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Existing meeting; candidate meetings that overlap and that begin exactly when it ends. |
| Expected Output | Overlap produces a visible non-blocking advisory and can be committed; adjacency does not trigger the warning. |
| Test Steps | 1. Select the overlapping section, inspect the warning, then explicitly continue.<br>2. Repeat with the adjacent section. |
| Priority | P1 |

### TC-08 — Claim the final seat concurrently

| Field | Specification |
| --- | --- |
| Test Case | TC-08: Claim the final seat concurrently |
| Related Use Case / Requirement | FR-07; NFR-04; UC-03 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | A section with one remaining seat and 50 eligible students. |
| Expected Output | Exactly one student holds the seat, no capacity is exceeded, and the Redis count agrees with committed state. |
| Test Steps | 1. Send 50 simultaneous registration requests; wait for persistence to settle; inspect responses, committed enrollments, and Redis capacity. |
| Priority | P1 |

### TC-09 — Drop a section

| Field | Specification |
| --- | --- |
| Test Case | TC-09: Drop a section |
| Related Use Case / Requirement | FR-08; UC-04 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Owned lab-linked enrollment; allowed and closed drop windows; second student's enrollment. |
| Expected Output | The valid drop removes both meetings and returns one seat. Invalid drops leave enrollment and seat count unchanged. |
| Test Steps | 1. Drop the owned section in the allowed window, then try to drop in a closed window and to drop another student's section. |
| Priority | P1 |

### TC-10 — View weekly timetable

| Field | Specification |
| --- | --- |
| Test Case | TC-10: View weekly timetable |
| Related Use Case / Requirement | FR-13; UC-05 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Student with enrolled sections across two weeks and CS1/CS2. |
| Expected Output | Only selected-period meetings appear, with correct section, room, building, campus, and instructor. |
| Test Steps | 1. Open the timetable, change semester/week, and compare each meeting to enrollment data. |
| Priority | P1 |

### TC-11 — Enter component scores

| Field | Specification |
| --- | --- |
| Test Case | TC-11: Enter component scores |
| Related Use Case / Requirement | FR-17; UC-08 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Draft sheet with configurable rubric; assigned and unassigned lecturers. |
| Expected Output | Valid scores persist and draft totals update. Invalid or unauthorized edits are rejected without changing previous scores. |
| Test Steps | 1. Save valid one-decimal scores; try values below 0, above 10, and extra precision; try an unassigned account. |
| Priority | P1 |

### TC-12 — Submit grade sheet

| Field | Specification |
| --- | --- |
| Test Case | TC-12: Submit grade sheet |
| Related Use Case / Requirement | FR-18; UC-14 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Complete Draft sheet, incomplete Draft sheet, Primary and non-primary lecturers. |
| Expected Output | Only the valid sheet changes to Submitted. Failed attempts leave Draft state and scores intact. |
| Test Steps | 1. Submit the complete sheet as Primary Lecturer; try editing it afterward.<br>2. Attempt submission of incomplete/invalid-weight sheets and submission by non-primary lecturer. |
| Priority | P1 |

### TC-13 — Finalize and view grades

| Field | Specification |
| --- | --- |
| Test Case | TC-13: Finalize and view grades |
| Related Use Case / Requirement | FR-15, FR-19; UC-09, UC-15 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Submitted grade sheet, seeded credit weights and retaken course, student and staff accounts. |
| Expected Output | Official results become visible once, GPA/credits follow PA2 rules, and unauthorized or stale actions do not alter the finalized record. |
| Test Steps | 1. Finalize as staff; inspect student's breakdown, credits and GPA; repeat finalization or attempt it as a lecturer. |
| Priority | P1 |

### TC-14 — Submit administrative request

| Field | Specification |
| --- | --- |
| Test Case | TC-14: Submit administrative request |
| Related Use Case / Requirement | FR-21, FR-23; UC-10 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Student, valid request fields and synthetic attachment; invalid missing field and invalid upload. |
| Expected Output | Valid submission receives one tracking ID, Submitted status and history entry. Invalid submissions create no partial request or attachment reference. |
| Test Steps | 1. Submit the valid request, then attempt each invalid version after reset. |
| Priority | P1 |

### TC-15 — Review request and track status

| Field | Specification |
| --- | --- |
| Test Case | TC-15: Review request and track status |
| Related Use Case / Requirement | FR-22, FR-23; UC-11 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Submitted request, staff reviewer, student owner, second staff session. |
| Expected Output | Only allowed transitions commit. The owner sees the decision, feedback and actor/time history; a stale decision leaves the current state intact. |
| Test Steps | 1. Move the request into review and approve, reject, or request information on separate seeded copies.<br>2. Try a second decision from a stale session; inspect the owner's history. |
| Priority | P1 |

### TC-16 — Administer registration windows

| Field | Specification |
| --- | --- |
| Test Case | TC-16: Administer registration windows |
| Related Use Case / Requirement | FR-25; UC-16 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Two tracks/cohorts, one staff account, one student in each audience. |
| Expected Output | Only the targeted audience can register while the window is open. Closing or suspending it blocks later operations that require an open window. |
| Test Steps | 1. Open a window for one audience and attempt registration from both; suspend or close it and retry. |
| Priority | P1 |

### TC-17 — Configure course section

| Field | Specification |
| --- | --- |
| Test Case | TC-17: Configure course section |
| Related Use Case / Requirement | FR-26; UC-12 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Valid section with linked Theory/Practice meetings; invalid room, time, capacity or instructor reference. |
| Expected Output | Valid data persists. Invalid updates explain the problem and leave the previous configuration intact. |
| Test Steps | 1. Save the valid configuration, then try each invalid change. |
| Priority | P1 |

### TC-18 — Deliver lifecycle notifications

| Field | Specification |
| --- | --- |
| Test Case | TC-18: Deliver lifecycle notifications |
| Related Use Case / Requirement | FR-28; UC-18 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Grade finalization, request-status change, and window-opening events; active and delayed worker. |
| Expected Output | Each authorized recipient gets the right in-app notification without duplicate display. The business result stays committed when delivery is delayed. |
| Test Steps | 1. Complete each business action; inspect the recipient inbox and linked record.<br>2. Repeat one event while the worker is delayed, then resume it. |
| Priority | P1 |

### TC-19 — Publish an audience-scoped announcement

| Field | Specification |
| --- | --- |
| Test Case | TC-19: Publish an audience-scoped announcement |
| Related Use Case / Requirement | FR-29; UC-17 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Staff author, Standard and Project-based students, one unauthorized author. |
| Expected Output | Only the chosen audience sees the announcement, and unauthorized publication changes nothing. |
| Test Steps | 1. Publish an announcement for one audience; open both student dashboards; attempt publication with the unauthorized account. |
| Priority | P1 |

### TC-20 — Verify non-functional requirements

| Field | Specification |
| --- | --- |
| Test Case | TC-20: Verify non-functional requirements |
| Related Use Case / Requirement | NFR-01–15 |
| Context | Portal67 PA3 test environment; baseline reset before this case. |
| Input Data | Pinned PA3 build and the workload, host, browser, and seed data required by each NFR. |
| Expected Output | Compare each result with its PA2 threshold. Record Pass, Fail, or Blocked separately for every NFR; one aggregate result is insufficient. |
| Test Steps | 1. Run a separate subcase for each NFR-01–15 using the workload in PA2 §6.2.<br>2. Record measurements and supporting logs. |
| Priority | P1 |

## Must-have traceability

| PA2 requirement | Planned cases |
| --- | --- |
| FR-01 | TC-01, TC-20 |
| FR-03 | TC-02, TC-20 |
| FR-04 | TC-03 |
| FR-06 | TC-04 |
| FR-07 | TC-05, TC-06, TC-08 |
| FR-08 | TC-09 |
| FR-09 | TC-07 |
| FR-13 | TC-07, TC-10 |
| FR-15 | TC-13 |
| FR-17 | TC-11 |
| FR-18 | TC-12 |
| FR-19 | TC-13, TC-18 |
| FR-21 | TC-14 |
| FR-22 | TC-15 |
| FR-23 | TC-14, TC-15 |
| FR-25 | TC-06, TC-16, TC-18 |
| FR-26 | TC-17 |
| FR-28 | TC-18 |
| FR-29 | TC-03, TC-19 |

Coverage in this table means a case is planned. It does not mean the requirement has passed.
