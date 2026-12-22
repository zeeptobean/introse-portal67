# PA5 findings and regression plan

[Execution record](test-execution-report.md) · frontend bfd3557 · 20 December 2026

## D01 · TC-02 · Email sign-in · Medium · Needs requirements review

Run the seeded API suite with the student email uppercased and padded with spaces. PA04 expects 200. The gateway returned 401 while normalized institutional IDs succeeded. The auth store looks up institutional_id. Ask the requirements owner whether FR-01 includes email. Retest both identifiers after the decision and retain the identical invalid-login response check.

## D02 · TC-07 · Student dashboard · High · Awaiting integration

Sign in as a student and visit /dashboard. The page shows “Dashboard content coming soon.” PA04 expects daily meetings, GPA, earned credits, pending requests and announcements. [PR 20](https://github.com/zeeptobean/introse-portal67/pull/20) is outside this build. After integration compare each value against its source page and repeat with an empty day.

## D03 · TC-19 · Score precision · High · Parser mismatch

From src/frontend with Node 24 run the following command.

```sh
node --input-type=module -e "import {parseScore} from './src/routes/(app)/lecturer/lecturer.ts';console.log(parseScore('8.25'))"
```

Expected rejection. The helper returned 8.3. TestSaveGradesValidation rejects 8.25 on the server. The input uses step 0.1. Browser submission and persistence of a rounded score remain unconfirmed. Retest typed and pasted values, verify that an invalid batch leaves all grades unchanged and confirm 0.0 and 10.0 still save.

## D04 · TC-30 · Tuition description · Confirmed against PA04

With the pa5 build tag, TestPA5ChargeDescription posts a charge to /api/affairs/staff/charges as Affairs staff for student 1 and term 1 with amount 1000. A 200-character description returned 201 Created as expected. A 201-character description also returned 201 Created instead of 400. The test uses an isolated migrated database. Retest both lengths after reconciling the implementation with PA04.

## D05 · TC-34 · Accessibility · Open

Run the local browser suite and inspect per-route axe JSON. Across 15 visits svg-img-alt failed on 15, label-content-name-mismatch on 10, color-contrast on three and select-name on one. Counts include two roles on /work. Review the affected selectors and repeat keyboard checks. Lighthouse covered only login.

The normalized email check for D01 passed locally. The dashboard rendered grades and the new announcement for D02. Complete the remaining manual comparisons before acceptance.

## Regression order

1. Repeat D02 and D03 on the integrated build. Record the revision and observed API and UI results.
2. Resolve D01 and D04 with the requirements owner. Preserve the original observations when updating expected results.
3. Repeat concurrent enrollment, drop retries and outbox rollback with isolated fixtures. Complete the partial cases and schedule load, clean startup, Lighthouse and SSO checks before sign-off.
