# 3 Testing

## Regression update, 22 December 2026

The test branch combined main `f4ff14c` and the PA4 planning branch `dea1e28`. **PA4 exit criteria remain unmet.** The charge boundary regression passed. All 15 browser views still failed TC-34. The original 21 December results below are a historical baseline.

| Check | Latest observation |
| --- | --- |
| Go | 88 top-level tests passed with the pa5 tag, including TestPA5ChargeDescription. Core statement coverage was 75.4%. Vet passed. |
| Frontend | 108 Vitest tests and 12 grade checks passed. Type checks and build passed. |
| API and system | 26 API checks and four browser scenarios passed against disposable local data. |
| D04 / TC-30 | The endpoint returned 201 for 200 characters and 400 for 201 characters. This verifies the boundary in [#53](https://github.com/zeeptobean/introse-portal67/issues/53). Review the remaining payment and balance conditions separately. |
| D05 / TC-34 | The Node 24 browser rerun recorded missing SVG alternatives on 15 views, label mismatches on 10, insufficient contrast on three and an unnamed select on one. Counts overlap. |
| k6 burst | 2,000 of 2,000 reads passed. Grade and section p95 values were 129.01 ms and 141.71 ms. |
| k6 sustained | 19,802 of 19,802 reads passed in three minutes with zero dropped iterations. Grade and section p95 values were 57.09 ms and 82.33 ms. Other local checks ran concurrently, so these figures are unsuitable for direct benchmark comparisons. |
| CI | [PR #76](https://github.com/zeeptobean/introse-portal67/pull/76) passed verification, integration and E2E checks at `04e5636`. Image publication was skipped. |

Local evidence under `test-results/1797927577543` corresponds to `fdc3bd7`. Node 25.2.1 was outside the supported range. Its browser run stopped after three routes and reported a missing dashboard GPA label. The Node 24.18.0 rerun against the same stack reached all 15 views and did not reproduce the GPA failure. See `browser24.log` and `node24/*.axe.json`. The overall run remains failed.

The initial setup lacked the new Markdown dependency. The updated wrappers install from the frozen lockfile. A concurrent quick build exhausted memory. An isolated Windows quick run at `04e5636` with Node 24.18.0, pnpm 12.29.0 and two workers passed (`test-results/1797928039553`). Raw artifacts remain local. Acceptance sign-off, write throughput and CPU isolation remain pending.

## Original cycle, 21 December 2026

## 3.1 Test Execution Summary

**The PA4 exit criteria were not met.** Two failures were open at the end of this cycle. The charge endpoint accepted descriptions beyond the specified limit, and accessibility checks failed on all 15 browser visits. Acceptance sign-off, registration write throughput and fault isolation are still pending.

The team tested the seeded application on 21 December 2026 with Windows, Node.js 24.18, Go 1.26.12, PostgreSQL 18, Redis 8.12.2 and Microsoft Edge. The full run used application code from [6aad918](https://github.com/zeeptobean/introse-portal67/commit/6aad918) with the test changes recorded in [8596d6c](https://github.com/zeeptobean/introse-portal67/commit/8596d6c). After [PR #38](https://github.com/zeeptobean/introse-portal67/pull/38) changed section validation on main, both the existing academic setup test and a new duplicate-code regression passed. The team reran the affected tests only.

| Level | Planned | Executed | Passed | Failed | Blocked |
| --- | ---: | ---: | ---: | ---: | ---: |
| Unit | 123 | 123 | 123 | 0 | 0 |
| Integration | 44 | 44 | 43 | 1 | 0 |
| System | 45 | 45 | 30 | 15 | 0 |
| Acceptance | 6 | 0 | 0 | 0 | 0 |

The first three rows count distinct executable checks selected for this cycle. Integration includes 43 Go tests from the original run and the new section regression. The repeated setup test counts once. System includes 26 gateway tests, four use-case scenarios and 15 browser visits with accessibility assertions. A failing visit counts once even when the test framework also reports a failed parent suite. The [six acceptance scenarios](https://github.com/zeeptobean/introse-portal67/blob/dea1e28/docs/test/test-level-cases.md) await review. None has a recorded acceptance verdict.

The automated checks passed **196 of 212 (92.45%)**. This rate does not establish the PA4 case pass rate. The 45 PA4 cases group multiple checks and require separate review. PA4 requires full execution of planned Must-have coverage, at least 90% passing, all acceptance scenarios passing, verified non-functional targets and no open Critical or High defects. The current evidence cannot establish those conditions.

| Performance check | Result |
| --- | --- |
| k6 burst, 100 virtual users | 2,000 of 2,000 reads succeeded. Grade p95 was 81.86 ms and section p95 was 175.32 ms. |
| k6 sustained, three minutes | 19,802 of 19,802 reads succeeded at 109.82 requests/s with zero dropped iterations. Both p95 values stayed below 300 ms. |
| Last-seat contention | No over-allocation with 1, 2, 16 or 50 concurrent attempts. |
| Service health | All 21 responses returned HTTP 200 in at most 46.57 ms. |

## 3.2 Test Case Results

The [PA4 catalog](https://github.com/zeeptobean/introse-portal67/blob/dea1e28/docs/test/test-cases.md) contains 45 cases. **17 passed, 2 failed, 24 have partial evidence, 1 was blocked and 1 was not run.** Partial means that at least one expected outcome still needs verification. These cases remain outside the pass count. TC-39 uses PR evidence. TC-29 includes the retest after the latest main update.

| Test case | Actual result | Status | Defect ID |
| --- | --- | --- | --- |
| TC-01 | Three role logins returned the expected identity. Both staff roles reached their work queue. | Pass | — |
| TC-02 | Padded identifiers and mixed-case email signed in successfully. | Pass | D01 |
| TC-03 | Exhausted identifier and IP counters returned 429 at the handler. | Pass | — |
| TC-04 | Unknown ID and wrong password returned the same 401 response. | Pass | — |
| TC-05 | Inactive credentials were rejected in the service. Confirm the sign-in HTTP 403. | Partial | — |
| TC-06 | Anonymous calls returned 401. Student access to staff resources and another student's request returned 403. Complete DT-7. | Partial | — |
| TC-07 | Today showed GPA, credits and the new announcement. Confirm daily schedule and pending counts against source data. | Partial | D02 |
| TC-08 | CSC13002 returned course, room and period data. Verify eligibility after changing term. | Partial | — |
| TC-09 | Registration returned 202. Replaying the key reused the operation. Check paired practice enrollment. | Partial | — |
| TC-10 | A lecturer received 403. Repeat with an inactive student. | Partial | — |
| TC-11 | An unknown section returned 404 for a student. | Pass | — |
| TC-12 | The service included opening and excluded closing. Verify the exact drop deadline through HTTP. | Partial | — |
| TC-13 | A fresh key for an active enrollment returned AlreadyEnrolled at 39/40. Confirm HTTP 409. | Partial | — |
| TC-14 | Seat 40 succeeded and student 41 was refused. Verify the HTTP response at capacity. | Partial | — |
| TC-15 | At 1, 2, 16 and 50 simultaneous requests, zero or one available seat produced exactly zero or one successful claim. | Pass | — |
| TC-16 | Overlapping enrollment returned a nonblocking warning. Confirm the class warning in the registration UI. | Partial | — |
| TC-17 | Drop released the last seat. A replay preserved the second student's claim. Verify all unauthorized drop paths. | Partial | — |
| TC-18 | Schedule and exam pages opened. Both conflicting exams appeared. Check theory and practice overlays. | Partial | — |
| TC-19 | Submission rejected 8.25 and accepted 0.0 and 10.0. Check whether draft saving persists a rounded value. | Partial | D03 |
| TC-20 | Grade guards ran. Reconcile every permission, missing section and sheet-state combination with DT-3. | Partial | — |
| TC-21 | A valid draft saved once and an unchanged retry added no audit entry. | Pass | — |
| TC-22 | Retake and missing conversion tests passed. Complete the letter-grade boundary table. | Partial | — |
| TC-23 | The primary lecturer submitted a complete draft. TA submission, missing scores and invalid weights were rejected. | Pass | — |
| TC-24 | Return, resubmission, finalization and a grade correction succeeded. Verify the blank comment rule and official credit totals. | Partial | — |
| TC-25 | Invalid types and purpose lengths 0 and 1001 were refused. Lengths 1 and 1000 were accepted. | Pass | — |
| TC-26 | My Requests returned the student's own request with current status and history. | Pass | — |
| TC-27 | Unauthorized and stale decisions returned 403 and 409. Verify the remaining decision-table combinations. | Partial | — |
| TC-28 | Window transitions and outbox counts passed. Complete invalid timestamp permutations. | Partial | — |
| TC-29 | PR #38 retest passed. Different courses shared a code and rescheduling returned 200. Same-course duplication returned 409. Some input boundaries remain open. | Partial | #35 |
| TC-30 | The charge endpoint accepted 201 characters with HTTP 201. PA04 requires rejection above 200. | Fail | D04 |
| TC-31 | Voiding restored the previous balance. A new payment counted once. Explicit replacement linkage remains unverified. | Partial | — |
| TC-32 | The student received a document status notification and marked it read. Verify the other event types end to end. | Partial | — |
| TC-33 | Staff published a global notice. The student saw it on Today. Audience tests covered restricted groups. | Pass | — |
| TC-34 | All 15 route visits reported SVG alternative-text violations. Other findings included contrast and control names. | Fail | D05 |
| TC-35 | An outbox error rolled back enrollment. Relay retry delivered two events and a subsequent pass delivered none. | Pass | — |
| TC-36 | Both read profiles passed. Sustained p95 was 50.10 ms for grades and 87.36 ms for sections. Concurrent write throughput remains unverified. | Partial | — |
| TC-37 | No CPU saturation trial ran on the local Windows stack. Run the Linux isolation script. | Not run | — |
| TC-38 | The Argon2id parameter test matched NFR-05. | Pass | — |
| TC-39 | The PR #22 Compose job reached readiness in 15,652 ms against a 60,000 ms limit. | Pass | — |
| TC-40 | No institutional SSO test provider or provisioned identity was available. | Blocked | — |
| TC-41 | The registration service rejected a restricted track. Confirm HTTP 403. | Partial | — |
| TC-42 | Clarification, revision, approval and completion produced seven history entries. | Pass | — |
| TC-43 | Access expired at +901 s and expired refresh records were rejected. Verify the full gateway expiry sequence. | Partial | — |
| TC-44 | Compressed JS and CSS totaled 209,978 bytes. Simulated mobile FCP was 1,483 ms against the 1,500 ms limit. | Pass | — |
| TC-45 | All 21 local health requests returned 200. The longest sample was 46.57 ms. | Pass | — |

## 3.3 Defect List

Severity and priority are proposed for team review. D01–D05 are local tracking IDs. A dash indicates that no verified fix PR is available.

| ID | Summary | Severity | Priority | Status | Found by (TC) | Fixed in (PR) |
| --- | --- | --- | --- | --- | --- | --- |
| D01 | Normalized institutional email previously returned 401. | Medium | P3 | Retest passed | TC-02 | [#25](https://github.com/zeeptobean/introse-portal67/pull/25), [identity change](https://github.com/zeeptobean/introse-portal67/commit/d328dfa) |
| D02 | The student dashboard previously showed a placeholder. | High | P2 | Placeholder resolved. Widget review pending. | TC-07 | [#20](https://github.com/zeeptobean/introse-portal67/pull/20) |
| D03 | The score parser rounds 8.25 to 8.3. Submission blocks the invalid score. | High | P2 | Draft persistence under review | TC-19 | — |
| D04 | A 201-character charge description returned 201 Created instead of 400. | Medium | P3 | Open | TC-30 | — |
| D05 | axe found missing SVG alternatives on 15 visits, label mismatches on 10, contrast issues on three and an unnamed select on one. | High | P2 | Open | TC-34 | — |
| [#35](https://github.com/zeeptobean/introse-portal67/issues/35) | An unrelated course with the same section code prevented rescheduling. | High | P2 | Closed. Regression passed. | TC-29 retest | [#38](https://github.com/zeeptobean/introse-portal67/pull/38) |

The D04 regression should reject 201 characters and retain the valid 200-character case. For D05, repeat all four role sessions after remediation and verify keyboard navigation and screen-reader labels manually.

## 3.4 Unit Tests and Coverage

| Framework | Scope | Passed / Executed |
| --- | --- | ---: |
| Go testing | Isolated validation, calculation, mapping, authentication and handler checks | 41 / 41 |
| Vitest through Vite+ | Frontend helpers and components across 15 test files | 70 / 70 |
| Node.js test runner | Grade boundaries, precision, roster completeness and submission guards | 12 / 12 |

Go reported **75.0% statement coverage** for auth, academics, documents, gateway and service, above the PA4 target of 70%. The profile combines unit and integration runs. It does not measure every backend package or frontend code. Go vet, Svelte checks and the frontend build passed. Branch coverage was not measured.

**Figure 3.1.** Go coverage report, total and source detail. Local evidence files `coverage-total.png` and `coverage-detail.png` accompany `coverage.html`.

## 3.5 Automated System Tests

Playwright opened a fresh Edge context for each scenario. All four scenarios passed. The separate axe checks in Section 3.2 identified accessibility defects.

| Use case | Scenario | Test script (file / link) | Result |
| --- | --- | --- | --- |
| UC-01 Sign in | Main flow. Sign in with an active student account. | [UC-01-main](https://github.com/zeeptobean/introse-portal67/blob/8596d6c/tests/pa5/system.test.cjs) | Pass. HTTP 200, Today and earned credits appeared. |
| UC-01 Sign in | Alternative flow. Submit an incorrect password. | [UC-01-invalid-password](https://github.com/zeeptobean/introse-portal67/blob/8596d6c/tests/pa5/system.test.cjs) | Pass. HTTP 401, visible alert, login page retained and no access token stored. |
| UC-02 Browse sections | Main flow. Search for CSC13002. | [UC-02-main](https://github.com/zeeptobean/introse-portal67/blob/8596d6c/tests/pa5/system.test.cjs) | Pass. The matching course and seat counts appeared. |
| UC-02 Browse sections | Alternative flow. Search for a nonexistent course. | [UC-02-no-results](https://github.com/zeeptobean/introse-portal67/blob/8596d6c/tests/pa5/system.test.cjs) | Pass. The previous match disappeared and the page displayed “No results”. |

**Figure 3.2.** The four screenshot filenames match the scenario names above, followed by `.png`. The execution log is `system.log`.

## 3.6 Continuous Integration

[PR #22](https://github.com/zeeptobean/introse-portal67/pull/22) ran on commit [5d5b18d](https://github.com/zeeptobean/introse-portal67/commit/5d5b18d). GitHub Actions reported successful results for the following jobs.

| CI configuration | Stages | Evidence |
| --- | --- | --- |
| [Frontend](https://github.com/zeeptobean/introse-portal67/blob/5d5b18d/.github/workflows/frontend.yml) | Install dependencies, lint, type-check, run unit tests, build and check compressed bundle size | [Successful verify job](https://github.com/zeeptobean/introse-portal67/actions/runs/50762071897/job/156643674734) |
| [Backend](https://github.com/zeeptobean/introse-portal67/blob/5d5b18d/.github/workflows/backend.yml) | Start PostgreSQL and Redis, run Go tests with race detection, check coverage and run vet | [Successful integration job](https://github.com/zeeptobean/introse-portal67/actions/runs/50762071853/job/156643674079) |
| [End-to-end](https://github.com/zeeptobean/introse-portal67/blob/5d5b18d/.github/workflows/e2e.yml) | Build and start Compose, check readiness and service health | [Successful E2E job](https://github.com/zeeptobean/introse-portal67/actions/runs/50762072014/job/156643674082) |

**Figure 3.3.** Successful frontend verification on PR #22, local screenshot `ci.png`. The four Playwright scenarios in Section 3.5 ran locally after this PR. The CI result covers the earlier application build.

The local evidence folder is `test-results/1797859536413/`. The [execution guide](how-to-run.md) describes setup and the [traceability matrix](traceability-matrix.md) maps case IDs to their requirements.
