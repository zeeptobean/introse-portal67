# PA5 test execution and summary

## Local run without Docker, 21 December 2026

Windows, Node 24, Go 1.26.12, PostgreSQL 18 and Redis 8.12.2 on the 5f957f0 application baseline. The local runner returned a nonzero status.

| Check | Observed result |
| --- | --- |
| Frontend and grade submission | 70 and 12 tests passed respectively. Type check and build succeeded. |
| Go with pa5 tag | 83 passed, one failed (D04). Core coverage 75.0%. Vet passed. |
| Gateway | 26/26 passed including email sign-in and the request-to-notification workflow. |
| Service health | 21/21 responses from seven processes met the 50 ms limit. |
| Browser | 15 visits across four accounts produced screenshots. TC-34 failed. See D05. |
| Lighthouse login | Simulated mobile FCP 643 ms, accessibility 1.00. Client bundle 209978 gzip bytes. |

Docker startup, race detection and Linux performance tests remain outstanding. This run supersedes earlier observations only for the checks rerun.

## Additional regression evidence

On the test branch based on cb5f346, the local Windows Go 1.26.12 run with PostgreSQL 18 and Redis 8.12.2 used the pa5 tag, one package at a time and no race detector. Of 83 top-level tests, 82 passed, one failed (D04) and none skipped. Core statement coverage was 75.0%. The payment void and replacement amount checks and the seven-event request workflow passed. The new drop replay test passed separately after this run. These counts describe Go tests, not PA04 verdicts.

The quick wrapper passed all four stages and produced the 45-row CSV and compressed archive. The expanded gateway, browser, accessibility, Lighthouse, Linux performance and containerized race runs remain unverified on this revision. Use the [manual checklist](manual-test-checklist.md) to complete the evidence.

## Regression update after merging main on 21 December 2026

[How to run the suites](how-to-run.md)

The original table below describes the previous build. On the merged source (1729b78 plus branch tests), frontend tests passed 70/70, type checking and build succeeded, and all 12 grade submission checks passed. TC-19 blocks 8.25 at submission. The parser still rounds it, so draft saving needs separate verification.

PostgreSQL 18 passed the fresh-key duplicate check at 39/40, the final admission and rejection at capacity with 40 distinct students remaining. All eight contention subtests passed. These results cover service behavior for TC-13 through TC-15. HTTP responses still require verification.

Local Go tests without external services exited successfully. The new isolated Compose configuration validated, but Docker ran out of memory and the engine did not recover during verification. No new full-stack API, Edge workflow, race-detector or k6 result is claimed. Retest the integrated dashboard before closing D02.

## Historical run

20 December 2026 · frontend bfd3557 · test additions through 3cedc19

[PA04 case catalog](https://github.com/zeeptobean/introse-portal67/blob/dea1e28/docs/test/test-cases.md) · [Findings and regression plan](defect-report.md)

**Acceptance remains open.** Of 45 cases, 12 passed at the stated test level, 3 failed, 25 have partial evidence, 4 were not run and 1 was blocked. A failed assertion takes precedence over incomplete coverage. Partial cases still require the checks listed below. Suite counts overlap with cases.

## Environment and reproduction

- On Windows with Node 24.18.0, use the local seeded Compose gateway on port 8080. Supply PA5_PASSWORD through the environment and run `node --test tests/pa5/student-api.test.mjs` from the repository root. Nine checks passed and TC-02 failed. Use isolated fixtures because sign-in affects rate counters.
- Go 1.26 Alpine with isolated PostgreSQL 18 and Redis 7.2 and repository contracts mounted. All 75 top-level tests passed with zero skips. Statement coverage was 74.0% across auth, academics, documents, gateway and service. Local run omitted the race detector.
- In src/frontend, run `vp test run` and set BACKEND_URL to http://127.0.0.1:8080 before `vp build`. All 23 tests passed and the build succeeded. The baseline format check flagged 13 files.
- Edge with Playwright at 375, 768 and 1280 CSS pixels showed no horizontal overflow on dashboard, registration, schedule, exams, grades, requests and tuition. Both CSC13002 and MTH00003 displayed reciprocal exam warnings for 5 January 2027. Grades showed ungraded entries for 2026-2.

## Results

| Case | Result | Observation and remaining work |
| --- | --- | --- |
| TC-01 | PASS | Three seeded roles signed in and /auth/me matched each identity. |
| TC-02 | FAIL | IDs normalized. The padded uppercase student email returned 401 (D01). |
| TC-03 | PASS | Handler returned 429 with exhausted identifier and IP counters (5 and 30 per 15 minutes). |
| TC-04 | PASS | Unknown ID and incorrect password returned identical 401 errors. |
| TC-05 | PARTIAL | Service returned ErrInactive. HTTP 403 remains unchecked. |
| TC-06 | PARTIAL | Anonymous results returned 401 and student access to the staff queue returned 403. Finish the ownership matrix. |
| TC-07 | FAIL | Dashboard displayed only a placeholder (D02). |
| TC-08 | PARTIAL | CSC13002 course search returned room and periods. Check term and eligibility filters. |
| TC-09 | PARTIAL | Registration returned 202 and committed once on replay. Check paired practice enrollment. |
| TC-10 | PARTIAL | Lecturer received 403. Repeat with an inactive student. |
| TC-11 | PASS | Missing section returned 404. |
| TC-12 | PARTIAL | Window checks included opening and excluded closing. Repeat at the exact drop deadline. |
| TC-13 | NOT RUN | Retry active enrollment with a fresh key. Same-key replay tests a different rule. |
| TC-14 | PARTIAL | Full one-seat section rejected claims. Verify 39/40 and 40/40 at the HTTP boundary. |
| TC-15 | PASS | TestParallelRegistrationDoesNotOverfill passed all eight combinations of 1, 2, 16 and 50 requests with zero or one free seat. Final database count stayed at one. |
| TC-16 | PARTIAL | CONFLICT_DETECTED allowed enrollment. Verify the visible warning. |
| TC-17 | PARTIAL | Drop retry preserved new claims and graded drop returned 409. Complete role checks. |
| TC-18 | PARTIAL | Weekly theory sessions appeared in F102. Check practice and overlap markers. |
| TC-19 | FAIL | Frontend parser rounded 8.25 to 8.3. Go validation rejected 8.25 (D03). |
| TC-20 | PARTIAL | Grade guards ran. Verify every role, assignment and sheet state against HTTP codes. |
| TC-21 | PASS | TestGradeSheetLifecycle saved 8.2 in Draft and unchanged retry produced no duplicate audit. |
| TC-22 | PARTIAL | GPA tests covered highest retake and missing conversions. Complete letter boundaries. |
| TC-23 | PASS | Primary lecturer submitted a complete sheet. Missing scores, invalid weights and TA submission were rejected. |
| TC-24 | PARTIAL | Return, resubmission, finalization and publication ran. Check blank return reason and official credits. |
| TC-25 | PARTIAL | Invalid type, empty purpose and 1001 characters rejected. 1000 accepted. Check one character. |
| TC-26 | PASS | API and My Requests showed submitted request 2 with history and revision 1. |
| TC-27 | PARTIAL | Document lifecycle exercised decisions. Complete stale and unauthorized decision checks. |
| TC-28 | PARTIAL | TestWindowLifecycle ran. Complete invalid timestamp permutations. |
| TC-29 | PARTIAL | TestAcademicSetupAfterSplit ran. Complete credit, capacity and weekday limits. |
| TC-30 | PARTIAL | Five balances, amounts and clock tolerance checked. Verify text limits (D04). |
| TC-31 | PARTIAL | Tuition page listed voided entries. Exercise replacement writes and role restrictions. |
| TC-32 | PARTIAL | Redis replay deduplication and recipient scoping passed. Check delivery across all event types. |
| TC-33 | PARTIAL | TestAnnouncementAudience passed. Verify rendering on the integrated dashboard. |
| TC-34 | PARTIAL | Seven routes fit all three viewport widths. Accessibility remains unchecked. |
| TC-35 | PASS | TestRegistrationOutbox rolled back on insert failure. Failed relay delivered zero, retry delivered two unchanged events and next run delivered zero. |
| TC-36 | NOT RUN | k6 throughput and p95 run pending. |
| TC-37 | NOT RUN | Flash crowd isolation run pending. |
| TC-38 | PASS | TestHashParamsMatchNFR05 verified Argon2id parameters. |
| TC-39 | NOT RUN | Existing Compose environment restarted. Measure a clean startup separately. |
| TC-40 | BLOCKED | Provisioned SSO test credentials unavailable. |
| TC-41 | PARTIAL | Standard-to-project registration returned ErrTrackRestricted. Verify HTTP 403. |
| TC-42 | PASS | Document service and handler covered clarification, resubmission, history and completion. |
| TC-43 | PARTIAL | Token verification rejected access at +901 seconds. Check HTTP 401 and refresh expiry after seven days. |
| TC-44 | PARTIAL | 45 production assets totaled 134843 gzip bytes. Lighthouse 4G first contentful paint pending. |
| TC-45 | PASS | All 21 local /api/health responses returned 200 within 50 ms. |

## Health samples

Elapsed milliseconds from a client on the Compose network, including response body. Three sequential requests per service provide a local smoke check only.

| Service | First | Second | Third |
| --- | ---: | ---: | ---: |
| Identity | 12.29 | 0.51 | 0.23 |
| Academic | 1.17 | 0.20 | 0.28 |
| Affairs | 4.90 | 0.29 | 0.34 |
| Notification | 5.21 | 0.42 | 0.24 |
| Registration | 2.59 | 0.30 | 0.34 |
| Grades | 1.35 | 0.28 | 0.23 |
| Gateway | 1.85 | 0.44 | 0.28 |
