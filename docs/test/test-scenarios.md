# Portal67 test scenarios (PA4)

**Status:** Planned, not executed.<br>
**Sources:** [PA2 requirements](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf), [test plan](test-plan.md).<br>
**Detailed steps:** [Test cases](test-cases.md), [cases by level](test-level-cases.md).

A scenario describes a user goal and the result the system should reach. The linked test cases specify inputs, actions, and expected results. During execution, record the actual result and evidence in PA5.

| Scenario | Business flow | Roles | Linked cases |
| --- | --- | --- | --- |
| TS-01 | Sign in, open a role dashboard, and access only permitted records | Student, Lecturer, Academic Affairs | TC-01–05, TC-40, TC-06, TC-07 |
| TS-02 | Find an eligible section, register, inspect timetable, and drop it | Student | TC-08, TC-09, TC-10–14, TC-41, TC-16, TC-17, TC-18 |
| TS-03 | Compete for the final seat without over-allocation or partial enrollment | Students, registration service | TC-13–15, TC-35, IT-02 |
| TS-04 | Enter, submit, finalize, and view grades | Lecturer, Academic Affairs, Student | TC-19–21, TC-23, TC-22, TC-24, TC-32 |
| TS-05 | Submit and track an administrative request through staff review | Student, Academic Affairs | TC-25, TC-26–27, TC-42, TC-32 |
| TS-06 | Configure sections and registration windows for a track and cohort | Academic Affairs, Student | TC-08, TC-09, TC-12, TC-41, TC-28, TC-29 |
| TS-07 | Publish announcements and deliver lifecycle notifications to the right audience | Academic Affairs, Student, Lecturer | TC-07, TC-32, TC-33 |
| TS-08 | Operate the deployed portal within PA2 non-functional limits | All roles, test harness | TC-06, TC-15, TC-34–39, TC-43–45 |
| TS-09 | Review simulated tuition and correct a payment | Staff, Student | TC-30, TC-31 |

## Alternative flow to test case map

Each branch below names an alternative outcome. The arrow points to the case that checks it. `TC` refers to the cross-level case catalog; the table then points to focused unit (`UT`), integration (`IT`), or system (`ST`) cases. Acceptance cases (`AT`) check the complete business outcome after these checks.

```mermaid
flowchart LR
  S1[TS-01 Sign in] --> A1{AF-01A Wrong or disabled account}
  S1 --> A2{AF-01B Wrong role or record owner}
  A1 --> C1[TC-04–05]
  A2 --> C2[TC-06]
  S2[TS-02 Registration] --> A3{AF-02A Overlap advisory}
  S2 --> A4{AF-02B Closed window, wrong cohort, duplicate or full}
  S2 --> A5{AF-02C Invalid drop}
  A3 --> C7[TC-16]
  A4 --> C6[TC-10–14, TC-41]
  A5 --> C9[TC-17]
  S3[TS-03 Final seat] --> A6{AF-03A Seat already taken or duplicate}
  S3 --> A7{AF-03B Persistence fails after claim}
  A6 --> D6[TC-13 and TC-14]
  A7 --> C8[TC-35 / IT-02]
  S4[TS-04 Grades] --> A8{AF-04A Invalid score}
  S4 --> A9{AF-04B Incomplete sheet or wrong lecturer}
  S4 --> A10{AF-04C Stale or unauthorized finalization}
  A8 --> C11[TC-19–21]
  A9 --> C12[TC-23]
  A10 --> C13[TC-22, TC-24]
```

```mermaid
flowchart LR
  S5[TS-05 Request] --> A11{AF-05A Missing field or invalid upload}
  S5 --> A12{AF-05B Reject or ask for information}
  S5 --> A13{AF-05C Stale staff decision}
  A11 --> C14[TC-25]
  A12 --> C15[TC-26–27, TC-42]
  A13 --> C15
  S6[TS-06 Administration] --> A14{AF-06A Wrong cohort or closed window}
  S6 --> A15{AF-06B Invalid section configuration}
  A14 --> C6[TC-10–14, TC-41 / TC-28]
  A15 --> C17[TC-29]
  S7[TS-07 Messages] --> A16{AF-07A Audience not authorized}
  S7 --> A17{AF-07B Notification worker delayed}
  A16 --> C19[TC-33]
  A17 --> C18[TC-32]
  S8[TS-08 NFR] --> A18{AF-08A Environment blocked or threshold failed}
  S9[TS-09 Tuition] --> A19{AF-09A Invalid amount or date}
  A19 --> T30[TC-30]
  S9 --> A20{AF-09B Payment already voided}
  A20 --> T31[TC-31]
  A18 --> C20[TC-34–39, TC-43–45]
```

| Alternative flow | Focused cases | Acceptance journey |
| --- | --- | --- |
| AF-01A Wrong/disabled account | TC-04–05, ST-01 | AT-05 |
| AF-01B Wrong role/owner | TC-06, IT-04, ST-01 | AT-05 |
| AF-02A Overlap advisory | TC-16, UT-02, ST-02 | AT-01 |
| AF-02B Invalid registration | TC-10–14, TC-41, UT-03, ST-02 | AT-01 |
| AF-02C Invalid drop | TC-17, IT-03, ST-02 | AT-01 |
| AF-03A Last seat unavailable/duplicate | TC-13–14, IT-01 | TS-03 |
| AF-03B Persistence failure | TC-35, IT-02 | TS-03 |
| AF-04A Invalid score | TC-19–21, UT-01, ST-03 | AT-02 |
| AF-04B Invalid grade-sheet submission | TC-23, UT-04, ST-03 | AT-02 |
| AF-04C Invalid finalization | TC-22, TC-24, IT-05, ST-03 | AT-02 |
| AF-05A Invalid request | TC-25, ST-04 | AT-03 |
| AF-05B Reject/request information | TC-26–27, TC-42, UT-06, ST-04 | AT-03 |
| AF-05C Stale decision | TC-27, IT-06 | AT-03 |
| AF-06A Wrong cohort/closed window | TC-12, TC-41, TC-28, UT-03, ST-05 | AT-06 |
| AF-06B Invalid section configuration | TC-29, ST-05 | AT-06 |
| AF-07A Wrong announcement audience | TC-33, ST-06 | AT-04 |
| AF-07B Delayed worker | TC-32, IT-05, IT-06 | AT-04 |
| AF-08A Blocked/failed NFR | TC-34–39, TC-43–45 | TS-08 |
| AF-09A Invalid amount or date | TC-30 | Supplementary |
| AF-09B Voided payment | TC-31 | Supplementary |

## TS-01 — Sign in and use role-scoped information

**Starting state:** Pre-provisioned accounts exist for each role. Student A and Student B own different records.<br>
**Main flow:** Each user signs in and opens their role dashboard. The student checks the displayed academic and request information.<br>
**Alternative flows:** A wrong password or disabled account is rejected without a usable token (TC-01–05, TC-40). Student A requests B's record, or a lecturer calls a staff-only API; the backend denies access without returning private data (TC-06).<br>
**Expected outcome:** Valid accounts reach the correct dashboard. The student dashboard reflects the seeded timetable, grades, requests, and announcements. Backend authorization denies wrong-role and cross-owner access without revealing private records. Invalid or disabled sign-in fails without a usable token.<br>
**Requirements:** FR-01, FR-03, FR-04; UC-01, UC-13.

## TS-02 — Register for a section and view the timetable

**Starting state:** An eligible student has an open window; the catalog includes a lab-linked section with spare capacity and another section that overlaps an existing meeting.<br>
**Main flow:** The student filters the catalog, registers for the lab-linked section, checks the weekly timetable, then drops the section during the allowed period.<br>
**Alternative flows:** An overlapping section shows an amber advisory and can be submitted after explicit confirmation (TC-16). A closed window, wrong cohort, duplicate course, or full section rejects registration without claiming a seat (TC-10–14, TC-41). A drop outside the allowed window or for another student's enrollment is rejected (TC-17).<br>
**Expected outcome:** The catalog shows only eligible offerings. Registration claims one seat and adds both Theory and Practice meetings. The overlap produces a visible advisory but does not block an explicit continuation. A valid drop removes both meetings and releases one seat.<br>
**Requirements:** FR-06–09, FR-13; UC-02–05.

## TS-03 — Resolve final-seat contention

**Starting state:** One seat remains in an open, eligible section; 50 distinct students are ready to register.<br>
**Main flow:** All clients submit at the same time. After the persistence worker settles, compare API outcomes, Redis seat count, and committed enrollments.<br>
**Alternative flows:** If a section is already full or the student is already enrolled, reject the request with no seat or enrollment change (TC-13–14, IT-01). If persistence fails after a seat claim, compensate or reconcile the claim so the final state contains no partial enrollment (TC-35, IT-02).<br>
**Expected outcome:** Exactly one student holds the last seat. The other attempts receive a clear rejection, and no Theory/Practice half-enrollment or excess seat allocation remains.<br>
**Requirements:** FR-07, NFR-04; UC-03.

## TS-04 — Publish official grades

**Starting state:** A section has a configurable grade rubric, enrolled students, a Draft sheet, and designated primary and non-primary lecturers.<br>
**Main flow:** An assigned lecturer enters component scores. The Primary Lecturer submits a complete sheet; Academic Affairs finalizes it; a student opens the official report.<br>
**Alternative flows:** Invalid scores leave prior values unchanged (TC-19–21). An incomplete sheet, invalid weights, or non-primary submission keeps the sheet in Draft (TC-23). Unauthorized or stale finalization leaves the official result unchanged (TC-22, TC-24).<br>
**Expected outcome:** Valid scores persist, only the Primary Lecturer can submit, and only authorized staff can finalize. The student sees finalized scores, credits, and GPA calculated from PA2 rules. Rejected actions preserve the prior sheet state. The finalization event reaches the intended notification inbox.<br>
**Requirements:** FR-15, FR-17–19, FR-28; UC-08–09, UC-14–15, UC-18.

## TS-05 — Process an administrative request

**Starting state:** A student has a valid synthetic attachment; a staff reviewer can access the request queue.<br>
**Main flow:** The student submits a request and follows its tracking ID. Staff reviews and approves it; the student reopens status and history.<br>
**Alternative flows:** Staff rejects the request or asks for more information, with feedback and an audit entry (TC-26–27, TC-42). Missing fields or invalid uploads stop submission without a partial request (TC-25). A stale staff decision is rejected and preserves the current state (TC-26–27, TC-42).<br>
**Expected outcome:** Submission creates one request with its attachment references and initial history. Each permitted decision updates status and audit history; the student sees the result and receives a notification. Invalid submissions and stale decisions leave the prior state intact.<br>
**Requirements:** FR-21–23, FR-28; UC-10–11, UC-18.

## TS-06 — Administer the catalog and registration period

**Starting state:** Standard and Project-based cohorts exist. Staff has a valid course, section, room, teaching assignment, and paired meeting schedule.<br>
**Main flow:** Staff saves the section and opens a registration window for one track/cohort. An eligible student browses and registers during that window.<br>
**Alternative flows:** A student from another track or cohort cannot use the window (TC-08, TC-10–14, TC-41). A closed or suspended window stops later registration (TC-28). An invalid room, schedule, capacity, or assignment keeps the previous configuration (TC-29).<br>
**Expected outcome:** Valid configuration persists. Only the targeted cohort sees eligible offerings and registers during the open window. Invalid configuration keeps the previous record; closing/suspending the window blocks later enrollment that requires it.<br>
**Requirements:** FR-06–07, FR-25–26; UC-02–03, UC-12, UC-16.

## TS-07 — Send audience-scoped information

**Starting state:** Staff can publish announcements; seeded users belong to different audiences. The notification worker can be paused and resumed in the test environment.<br>
**Main flow:** Staff publishes a program-specific announcement. Open dashboards from inside and outside that audience. Trigger a grade finalization, request decision, and window opening; inspect the intended notification inboxes.<br>
**Alternative flows:** A user outside the selected audience does not see the announcement (TC-33). If the worker is delayed, business actions remain committed and delivery resumes without duplicate visible notifications (TC-32). An unauthorized announcement attempt changes nothing (TC-33).<br>
**Expected outcome:** Only the intended audience sees the announcement. Each authorized recipient receives the relevant notification with a working link. A delayed worker does not undo the business action and does not create duplicate visible notifications when resumed.<br>
**Requirements:** FR-04, FR-28–29; UC-13, UC-17–18.

## TS-08 — Check non-functional behavior on the deployed stack

**Starting state:** The PA3 Docker Compose stack and seed data are reset; build, host, browser, and image versions are recorded.<br>
**Main flow:** Run the workloads and checks specified for each NFR in PA2 §6.2. Include concurrent registration, role and ownership attacks, browser viewport/accessibility checks, clean startup, and registration saturation while other services are in use.<br>
**Alternative flows:** If the environment or seed data is unreliable, mark the affected measurement Blocked and restore the baseline before rerunning it (TC-34–39, TC-43–45). If a measured threshold fails, record the actual value and evidence as Fail; do not substitute a result from another host or workload (TC-34–39, TC-43–45).<br>
**Expected outcome:** Record a separate measured result against each NFR-01–15 threshold. A scenario is not marked Pass from a single aggregate result; blocked measurements and their cause are reported.<br>
**Requirements:** NFR-01–15; supporting functional cases TC-06 and TC-15.

## TS-09 — Review simulated tuition

**Starting state** A student has a term charge of 100000 VND and no payments.

**Main flow** Staff records a payment, voids it and records a replacement linked by replaces_payment_id. The student checks the balance after each action.

**Alternative flows** Reject an invalid amount or future date (TC-30). Reject changes to a voided payment with 409 (TC-31).

**Expected outcome** Only active payments count. Verify no_charges, unpaid, partial, paid and credit on separate fixtures.

**Requirements** FR-27 (Should), UC-06 and UC-07.

## Execution notes

Run each scenario on a known build and fresh data state. Use separate copies or resets for alternative outcomes so one path does not affect another. Mark the scenario Pass only when every required linked case passes; otherwise record Fail, Blocked, or Not Run with the relevant case and defect ID. Scenario outcomes belong in PA5.
