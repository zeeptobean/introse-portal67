# Portal67 synthetic test data specification

**Status:** Proposed fixtures, not yet seeded in an application. Use these stable labels in the PA4 cases and replace them with generated database IDs in the PA5 run log.<br>
**Sources:** [PA2 requirements](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf).

## Reset and identity rules

Use a disposable Docker Compose test environment. Reset PostgreSQL and Redis together before independent cases, seed records in a documented order, and save the seed revision or checksum. Never use real student records or attachments. Password values belong in local test-only configuration, not in this file or the repository. The identifiers below are labels for fixtures; they are not claims that these records already exist.

| Label | Role / state | Track / cohort | Purpose |
| --- | --- | --- | --- |
| `STU-STD-01` | Active Student | STANDARD / cohort `C26` | Eligible registration, dashboard, grade and request owner |
| `STU-STD-02` | Active Student | STANDARD / `C26` | Second owner for IDOR and final-seat tests |
| `STU-PRJ-01` | Active Student | PROJECT_BASED / `C26` | Cross-track isolation |
| `STU-STD-OLD` | Active Student | STANDARD / `C25` | Wrong-cohort registration |
| `STU-DISABLED` | Disabled Student | STANDARD / `C26` | Failed sign-in |
| `LEC-PRIMARY` | Assigned Primary Lecturer | Section `SEC-LAB-01` | Grade entry and submission |
| `LEC-OTHER` | Assigned non-primary lecturer | Section `SEC-LAB-01` | Submission denial |
| `STAFF-AA-01` | Academic Affairs staff | All test cohorts | Window, catalog, grade and request decisions |

## Registration fixtures

| Label | Initial state | Expected use |
| --- | --- | --- |
| `WIN-STD-C26` | `OPEN` for STANDARD / `C26` | `STU-STD-01` can register; other cohorts cannot use this window |
| `WIN-STD-C25` | `CLOSED` for STANDARD / `C25` | Closed-window rejection |
| `WIN-PRJ-C26` | `OPEN` for PROJECT_BASED / `C26` | Project-based catalog partition |
| `COURSE-LAB-01` | Root course with `has_lab = TRUE` | One enrollment implies both meeting types |
| `SEC-LAB-01` | STANDARD / `C26`, max `2`, enrolled `0`, remaining `2` | Normal registration and drop |
| `SEC-LAST-01` | STANDARD / `C26`, max `1`, enrolled `0`, remaining `1` | Final-seat race; 50 distinct eligible accounts |
| `SEC-FULL-01` | STANDARD / `C26`, max `1`, enrolled `1`, remaining `0` | Capacity rejection |
| `SEC-DUP-01` | Second section of `COURSE-LAB-01` | Duplicate root-course rejection |
| `SEC-PRJ-01` | PROJECT_BASED / `C26` | STANDARD student must not register |

For `SEC-LAB-01`, set Theory on Monday 08:00–09:40 and Practice on Wednesday 08:00–09:40 at labeled CS1/CS2 rooms. Seed an existing Monday 09:00–10:00 meeting for overlap (`CONFLICT_DETECTED`) and another beginning 09:40 for adjacency. Use separate fixture copies for these alternatives. The expected enrollment count after a valid `SEC-LAB-01` registration is `1`, remaining seats `1`, and two timetable meetings. After a valid drop, count returns to `0`, remaining seats `2`, and both meetings disappear. For `SEC-LAST-01`, 50 simultaneous claims must leave one committed enrollment and zero remaining seats (NFR-04).

## Grade fixtures and expected arithmetic

| Label | Values | Expected calculation |
| --- | --- | --- |
| `SHEET-01` | Draft; components Midterm `40%`, Final `60%`; scores `8.0`, `9.0` | Weighted 10-point result `8.0 × 0.40 + 9.0 × 0.60 = 8.6`. Letter/4-point conversion must use the PA2 policy configured in the prototype. |
| `SHEET-BAD-WEIGHT` | Draft; weights `40%` + `59%` | Total `99%`; submission rejected by BR-10. |
| `SHEET-BAD-SCORE` | Draft; score `-0.1`, `10.1`, or `7.25` in separate runs | Each violates range or one-decimal precision; prior saved score stays unchanged. |
| `GPA-BASE` | Finalized 4-point course A: `3` credits × `3.0`; course B: `2` credits × `4.0` | Semester GPA `(9 + 8) / 5 = 3.40`. |
| `GPA-RETAKE` | Later final grade for course A: `4.0` for the same `3` credits | Cumulative GPA uses only highest A grade: `(12 + 8) / 5 = 4.00`; A credits counted once (BR-11). |

Do not infer the 4-point grade from `8.6` without the configured conversion table. The GPA fixtures provide 4-point values directly so the expected result is unambiguous.

## Administrative request and notification fixtures

| Label | Initial state | Expected use |
| --- | --- | --- |
| `REQ-01` | New student request with synthetic PDF attachment | Valid submission creates one ID, `Submitted` status and audit entry |
| `REQ-MISSING` | Same form without a required field | Validation error; no request row |
| `REQ-REVIEW` | Submitted request owned by `STU-STD-01` | Staff moves to Under_Review, then one decision; student sees history |
| `REQ-STALE` | Two reviewers loaded the same version | Second/stale decision rejected without extra history |
| `ANN-STD-01` | Announcement addressed to STANDARD / `C26` | Target dashboard displays it; Project-based account does not |
| `EVENT-GRADE-01` | Committed finalization for `SHEET-01` | One authorized notification with link to the grade record |

Store only synthetic fixture files. Note their filename, MIME type and size in the run log. The attachment limit and accepted file types must be confirmed from the implemented policy before boundary cases can receive a Pass/Fail result.

## Fixture to case map

| Fixtures | Primary cases |
| --- | --- |
| Accounts and role pairs | TC-01–04, IT-04, ST-01, AT-05 |
| Registration windows and sections | TC-04–10, UT-02–03, IT-01–03, ST-02, ST-05, AT-01, AT-06 |
| Grade sheets and GPA | TC-11–13, UT-01, UT-04–05, IT-05, ST-03, AT-02 |
| Requests, announcement and events | TC-14–19, UT-06, IT-06, ST-04, ST-06, AT-03–04 |
