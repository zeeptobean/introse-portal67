# Portal67 test plan (PA4)

**Status:** Planning. No test execution is claimed in this document.<br>
**Baseline:** [PA04 on main](https://github.com/zeeptobean/introse-portal67/blob/eb423c6/pa/PA4/T02-PA4.pdf) governs case IDs, priorities and automation flags. See also [PA2 requirements](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf).<br>
**Cases:** [Test cases and traceability](test-cases.md).
**Scenarios:** [End-to-end test scenarios](test-scenarios.md).
**Cases by level:** [Unit, integration, system, and acceptance cases](test-level-cases.md).
**Design and data:** [Test design](test-design.md), [synthetic fixture specification](test-data.md).<br>
**Execution record:** [PA5 run template](test-run-template.md).

## Objective and scope

Test whether the prototype meets PA2's Must-have behavior and the measurable non-functional requirements. Check results at the user interface and API, then inspect committed state when a workflow crosses PostgreSQL, Redis, or the notification worker. Record the build, input data, expected result, actual result, and evidence for each execution in PA5.

The functional baseline contains 19 Must-have requirements: FR-01, FR-03, FR-04, FR-06–09, FR-13, FR-15, FR-17–19, FR-21–23, FR-25–26, and FR-28–29. These cover sign-in and authorization, dashboard and catalog, section registration and timetable, grade workflow, document requests, registration-window administration, announcements, and notifications. The linked case list maps every ID to at least one planned case. TC-30 and TC-31 explicitly cover simulated tuition (FR-27, Should). Other Should/Could behavior may be explored if implemented and is not counted as Must-have coverage.

The prototype uses seeded records. Tests do not use production HCMUS data, move real money, or verify legally issued paper certificates. Institutional OAuth/SSO can be checked with a controlled callback; availability of the live identity provider is outside this plan. Log any undelivered Must-have behavior as a coverage gap.

## Test levels and ownership

| Level | Target and method | Owner |
| --- | --- | --- |
| Unit | Go domain rules with controlled clocks and stores; frontend component logic. Include validation, overlap detection, grade calculations, and state transitions. Measure NFR-13 statement coverage. | Developers |
| Integration | Service APIs with PostgreSQL 16, Redis 7, and the notification worker. Check persistence, duplicate requests, compensation, retries, and final-seat contention. | Developers and tester |
| System | User journeys through Nginx and the Svelte application in the full Docker Compose stack. Verify role-specific views and cross-service records. | Tester |
| Acceptance | PA2 Must-have acceptance criteria with Student, Lecturer, and Academic Affairs accounts; review deviations. | Tester and BA |

## Test types and techniques

- **Functional:** Follow PA2 use cases for successful and rejected actions. Check authorization at the backend as well as in the UI (FR-03).
- **Regression:** Re-run the failed case after a fix, then the nearby core journey. Run the Must-have smoke set after each deploy.
- **Performance and concurrency:** Use k6 for NFR-01–04. The specified workloads include 1,000 sustained GET requests, 100 concurrent enrollment users, a three-minute throughput test, and 50 claims on the final seat. Compare measured latency, throughput, errors, and over-allocation with the PA2 thresholds.
- **Security:** Check password storage, token lifetime and refresh, backend role restrictions, and attempts to read another user's records (NFR-05–07). Use synthetic identities.
- **Usability and accessibility:** Inspect 375px, 768px, and 1280px layouts, keyboard operation, and WCAG 2.1 AA criteria (NFR-08, NFR-10). Measure initial bundle and first paint for NFR-09.
- **Reliability and deployment:** Check durable business records and worker retry (NFR-11), service health (NFR-12), clean startup on a documented dual-core host (NFR-14), and service isolation while registration is saturated (NFR-15).

Use equivalence classes and boundary values for scores, rubric weights, enrollment capacity, registration dates, cohort eligibility, and uploads. Use decision tables where role, window, capacity, and duplicate enrollment combine. Use state-transition cases for grade sheets, requests, and registration windows. Timetable cases include adjacent, overlapping, and identical intervals, including paired Theory and Practice meetings. Developers measure statement and decision coverage for domain rules; testers verify observable behavior.

## Environment and data

Deploy the PA3 stack from a pinned commit: Nginx, Svelte, the auth/academic/registration/grades/affairs Go services, notification worker, PostgreSQL 16, and Redis 7. Record image versions, host CPU and RAM, OS, browser version, viewport, and test-data revision. Run core browser cases in current Chrome and Edge and at a 375px mobile viewport. Run load cases on a documented dual-core host with unrelated background load removed.

Seed Standard and Project-based students, primary and non-primary lecturers, Academic Affairs staff, and disabled accounts. Include open and closed windows, eligible and ineligible cohorts, sections with zero/one/multiple remaining seats, a lab-linked section, overlapping and adjacent meetings, draft/submitted/finalized grade sheets, a retaken course, requests in each lifecycle state, and simulated payment records. Use synthetic personal data and attachments. Reset PostgreSQL and Redis together before repeatable cases; compare seat counters with committed enrollments afterward.

## Entry, suspension, and exit

PA04 §2.6 requires green CI with ≥70% Go domain statement coverage (NFR-13), a clean Compose startup within 60 s and HTTP 200 within 50 ms on each of the five health endpoints. Smoke checks include JWT issuance.

Execute 100% of Must-have cases. Require ≥90% of executed cases to pass and 100% of acceptance scenarios to pass. Document workarounds for remaining Medium/Low issues and obtain Team Lead approval. Commit the final report under docs/test.

Begin integration and system execution when the PA2/PA3 baseline and cases are reviewed, the stack boots, seeded data is ready, core unit checks pass, and smoke checks confirm login, catalog retrieval, and database connectivity. Record any exception to these gates before running a case.

Pause an affected area if a critical defect prevents the main path or if test data/environment state becomes unreliable. Resume after a fix is deployed and the failed smoke or setup check passes. Other independent areas can continue.

Exit when every planned Must-have case has an actual result, all acceptance scenarios pass, no Critical or High defect remains open, performance and security evidence has been reviewed against PA2 thresholds, and fixed defects have passed regression. Record blocked or unimplemented cases separately; do not count them as passes. The final report and evidence belong in PA5.

## Defects and reporting

Create a GitHub issue for each reproducible defect. Include requirement and case IDs, commit, role, browser or API client, seed revision, steps, expected/actual results, severity, and screenshots or logs. Retest on the fixed build and close only after the expected result and related regression cases pass. Record execution date, environment, outcome (Pass/Fail/Blocked/Not Run), evidence link, and defect ID in the PA5 run report.

| Severity | Meaning for Portal67 |
| --- | --- |
| Critical | Data loss/corruption, protected-data exposure, or seat over-allocation; no safe workaround. |
| High | A Must-have journey fails or produces wrong official academic results, with no practical workaround. |
| Medium | Function is impaired but a documented workaround exists; no official data is wrong. |
| Low | Minor display or wording defect that does not change a business result. |

## Schedule, responsibilities, and tools

Plan in Week 8, run Go and Jest unit checks in Weeks 8–9, integrate and test the system in Weeks 9–10, then retest and review acceptance in late Week 10 before the Week 11 demo. Review progress each Wednesday before 23:59. Use Playwright, axe-core and Lighthouse for browser evidence.

| Stage | Work and deliverable | Owner | Tools |
| --- | --- | --- | --- |
| PA4 planning | Review PA2/PA3 baseline, scenarios, partitions, decision tables, cases and synthetic fixture specification. Record unresolved business-rule questions. | Tester with BA and developers | Markdown, requirement traceability table, GitHub review |
| Build preparation | Implement the seed/reset procedure and exact automated tests against real function names and routes; deploy a pinned build. | Developers with tester | Go `testing`, frontend test runner, Docker Compose, PostgreSQL, Redis |
| PA5 execution | Run unit and integration checks, then browser/system and BA acceptance cases. Record measurements and defects. | Developers for unit; tester for integration/system; tester and BA for acceptance | API client, Playwright or browser, k6, GitHub Issues |
| PA5 closure | Retest fixes, complete regression, review NFR evidence and exit criteria, and publish the run report. | Tester and BA; Team Lead reviews release decision | [Run log template](test-run-template.md), GitHub Issues |

These stages follow the project phase gates; exact dates and named assignees must be set by the team board. The tool names above are planned choices, not evidence that a runnable suite already exists.

## Risks

| Risk | Response |
| --- | --- |
| The prototype or a Must-have feature is unavailable | Mark linked cases Blocked and report the coverage gap; continue independent API or document review. |
| Redis and PostgreSQL disagree after a failed write | Reset both stores before rerun and inspect committed enrollment and seat count together. |
| Shared hardware distorts NFR timings | Pin the build and host, remove unrelated load, and report the full workload and measured distribution. |
| Live SSO cannot be used in the test environment | Use pre-provisioned demo accounts and a controlled callback; report the live-provider limitation. |
