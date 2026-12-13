# Portal67 test execution record (PA5 template)

Copy this file for each test run. The values below are fields to fill during execution, not results from a completed run. Keep evidence links in the copy; do not overwrite the PA4 case specifications.

## Run metadata

| Field | Value |
| --- | --- |
| Run ID / date and time | To record |
| Tester / reviewer | To record |
| Git commit / build or image tags | To record |
| Test environment / host CPU and RAM / OS | To record |
| Browser and viewport or API client | To record |
| PostgreSQL / Redis versions | To record |
| Seed revision or checksum / reset time | To record |
| PA2 and PA3 baseline versions | To record |

## Case results

Use one row for each executed `TC`, `UT`, `IT`, `ST`, `AT`, or NFR subcase. Status is `Pass`, `Fail`, `Blocked`, or `Not Run`. A blocked case needs a cause and an unblocking action. Do not infer a scenario Pass from unexecuted linked cases.

| Case ID | Requirement / scenario | Input fixture and variation | Expected output | Actual output / measurement | Status | Evidence link | Defect ID | Run time |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Example: TC-09 | FR-07 / TS-02 | `STU-STD-01`, `SEC-LAB-01` | One enrollment, two meetings, remaining `1` | To record | Not Run | To record | — | To record |

## Defect record

| Field | Value |
| --- | --- |
| Defect ID / issue link | To record |
| Summary and severity / priority | To record |
| Related requirement, scenario and case | To record |
| Build, role, browser/API client, seed revision | To record |
| Preconditions and numbered reproduction steps | To record |
| Expected and actual output | To record |
| Screenshot, API payload or logs | To record |
| Owner / fix commit / retest result | To record |

## NFR measurements

Record each NFR separately against its exact PA2 workload and threshold. Attach raw k6, browser, accessibility or startup evidence where relevant. A missing measurement is `Not Run` or `Blocked`, never `Pass`.

| NFR ID | Workload and host | PA2 threshold | Observed value | Status | Evidence |
| --- | --- | --- | --- | --- | --- |
| NFR-01 | To record | p95 ≤ 300 ms; p99 ≤ 800 ms for specified GET load | To record | Not Run | To record |
| NFR-02–15 | Create one row per NFR | Copy exact PA2 threshold before run | To record | Not Run | To record |

## Scenario and exit summary

| Scenario | Required linked cases | Pass / Fail / Blocked / Not Run | Evidence or blocker |
| --- | --- | --- | --- |
| TS-01–TS-09 | Copy from [scenario map](test-scenarios.md) as separate rows | Not Run | To record |

Track NFR-13 separately from the 45 numbered cases. Record the Go statement coverage report and CI status. At the end of the run, count planned, executed, passed, failed and blocked cases separately; list open Critical/High defects; and note whether the [test-plan exit criteria](test-plan.md#entry-suspension-and-exit) are met. Obtain BA review for acceptance decisions.
