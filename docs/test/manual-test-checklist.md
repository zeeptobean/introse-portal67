# PA05 acceptance and evidence checklist

Use a fresh demo stack for manual work. Follow the individual setup in [How to run](how-to-run.md). Use [the matrix](traceability-matrix.md) and [the PA04 document](../../pa/PA4/T02-PA4.pdf) for expected outcomes. Repeat for each applicable acceptance scenario. Record the AC identifier from the specification, tester, commit, date, browser, input, observed output, verdict, issue and evidence path.

- [ ] TC-01–06, 40, 43. Check inactive sign-in and role boundaries for two students, a lecturer and both staff roles. Verify expired access and refresh responses. For SSO require an approved test provider and provisioned and unprovisioned accounts. Keep blocked if unavailable.
- [ ] TC-07–18, 41. Compare Today with source data, check registration before opening, at opening, at closing and at the drop deadline. Confirm lab pairing, overlap warning, role restrictions, released seats and updated schedule. Capture the visible conflict and final seat counts.
- [ ] TC-19–24. As lecturer save a draft, try 8.25, then submit valid scores. Return the sheet as academic staff, revise and finalize. Compare student grades, earned credits and GPA against an independent calculation. Record the difference between save and submit.
- [ ] TC-25–29, 42. Check rejection, resubmission, completion, stale updates, staff windows and section limits. Compare the displayed history with the API.
- [ ] TC-30–33. Verify 200 and 201 character descriptions, balances, voiding, replacement linkage, recipient visibility and notification delivery. A new payment alone does not prove a replacement reference.
- [ ] TC-34. At 375, 768 and 1280 px check layout, tab order, visible focus, keyboard-only dialogs, zoom, screen-reader labels and error recovery. Review axe violations. Automated scans alone cannot establish WCAG conformance.
- [ ] TC-35–39, 44–45. Attach outbox and rollback evidence, k6 results, password hash parameter checks, startup timing from a clean environment, Lighthouse network settings and health samples. A warm startup is insufficient.
- [ ] For each failure file a sanitized issue with reproduction steps and severity. Repeat after a fix and attach before and after evidence. Record team lead approval for remaining lower-severity workarounds.

Use PASS only for fully observed cases. Keep PARTIAL, FAIL, BLOCKED and NOT RUN distinct. Report execution coverage separately from pass rate. Check PA04 page 10 before signing off, including all Must-have cases executed, at least 90% passed, all acceptance scenarios passed, measurable NFRs satisfied and no open Critical or High defects.
