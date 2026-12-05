# Portal67 test design (PA4)

**Status:** Planned. These tables define partitions and rules; no result has been observed.<br>
**Sources:** [PA2 §6 and business rules](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf), [seed data](test-data.md).

## Equivalence partitions and boundary values

| Input / rule | Valid partitions | Invalid partitions | Boundary examples | Cases |
| --- | --- | --- | --- | --- |
| Component score, FR-17 | Numeric `0.0`–`10.0`, one decimal | Below `0.0`, above `10.0`, more than one decimal, missing value when submitting | `-0.1`, `0.0`, `0.1`, `9.9`, `10.0`, `10.1`, `7.25` | UT-01, TC-11, TC-12 |
| Active rubric weight, BR-10 | All active components total exactly `100%` | Total below or above `100%`; incomplete score | `99%`, `100%`, `101%` | UT-04, TC-12 |
| Seat count, BR-04 | Positive remaining capacity | `0` remaining; duplicate active enrollment | `0`, `1`, `2` remaining; 50 claims for `1` seat | UT-03, IT-01, TC-06, TC-08 |
| Registration window, BR-01 | Operational status `OPEN` for the student's track and cohort | `CLOSED`, `SUSPENDED`, or another audience's `OPEN` window | Test immediately before/after status change; dates alone do not grant access | UT-03, ST-05, TC-06, TC-16 |
| Student track/cohort, BR-06 | Matching track/cohort | Standard student targeting Project-based; Project-based student targeting Standard without the required petition | One student on each side of the partition | UT-03, ST-02, TC-04, TC-06 |
| Timetable intervals, BR-03 | No overlap or overlap acknowledged after advisory | A warning is missing for true overlap | End equals next start; one-minute overlap; identical intervals | UT-02, TC-07 |
| Request fields and attachment, FR-21 | Required fields present with accepted synthetic upload | Missing required field, rejected upload, unauthorized record access | Empty vs one-character required field; file at documented size/type limit once implementation defines it | TC-14, ST-04 |
| Grade-sheet lifecycle, BR-12 | Draft → Submitted by Primary Lecturer; Submitted → Finalized by staff | Wrong actor, missing scores, repeated/stale transition | Just before/after transition; exact `100%` rubric | UT-04, TC-12, TC-13 |

The PA2 baseline does not fix upload size/type limits or exact window-edge inclusivity. Record the implemented policy and obtain BA agreement before assigning a Pass/Fail result for those boundaries. The fixtures below are proposals for repeatable tests, not claims about existing database records.

## Decision table: section registration

`Y` means the condition is satisfied. The overlap condition is advisory and does not determine eligibility. Reset the fixture between rows.

| Rule | Authorized student | Window OPEN for cohort | Track/cohort eligible | Free seat | No duplicate root course | Overlap | Expected result | Cases |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| R1 | Y | Y | Y | Y | Y | N | Commit one enrollment and claim one seat | UT-03, TC-05 |
| R2 | Y | Y | Y | Y | Y | Y | Show `CONFLICT_DETECTED`; commit only after explicit continuation | UT-02, TC-07 |
| R3 | N | Y | Y | Y | Y | N | Deny access; no mutation | IT-04, TC-02 |
| R4 | Y | N | Y | Y | Y | N | Reject for window; no mutation | UT-03, TC-06 |
| R5 | Y | Y | N | Y | Y | N | Reject for audience; no mutation | UT-03, TC-06 |
| R6 | Y | Y | Y | N | Y | N | Reject for capacity; no mutation | IT-01, TC-06 |
| R7 | Y | Y | Y | Y | N | N | Reject duplicate root course; no mutation | UT-03, TC-06 |

## Decision table: grade-sheet submission

| Rule | Primary Lecturer | Draft status | Scores complete/valid | Active weights = 100% | Expected result | Cases |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | Y | Y | Y | Y | Lock as Submitted and add one audit entry | UT-04, TC-12 |
| G2 | N | Y | Y | Y | Deny; retain Draft | UT-04, TC-12 |
| G3 | Y | N | Y | Y | Deny repeat/stale submission; retain current state | UT-04, TC-12 |
| G4 | Y | Y | N | Y | Reject incomplete/invalid score; retain Draft | UT-01, UT-04, TC-12 |
| G5 | Y | Y | Y | N | Reject weights; retain Draft | UT-04, TC-12 |

## State-transition coverage

| Object | Allowed path to test | Rejected path to test | Cases |
| --- | --- | --- | --- |
| Grade sheet | Draft → Submitted → Finalized | Non-primary submission; finalization before submission; second finalization | UT-04, IT-05, TC-12, TC-13 |
| Administrative request | Submitted → Under_Review → Approved/Rejected; Under_Review → Requires_Information | Decision from stale version or terminal state | UT-06, IT-06, TC-15 |
| Registration window | Configured/closed → OPEN → SUSPENDED/CLOSED | Student registration when not OPEN for their track/cohort | UT-03, ST-05, TC-16 |
| Enrollment | Not enrolled → committed → dropped | Duplicate root course; partial Theory/Practice enrollment; double seat release | IT-01–03, TC-05, TC-06, TC-09 |

## Coverage note

The [test-case traceability table](test-cases.md#must-have-traceability) lists all 19 Must-have FRs in PA2. Design coverage here is based on rules and inputs; it does not mean implementation or execution coverage. Once API routes and function signatures exist, replace provisional method labels in [level cases](test-level-cases.md) with exact names and add case IDs for every distinct automated test.
