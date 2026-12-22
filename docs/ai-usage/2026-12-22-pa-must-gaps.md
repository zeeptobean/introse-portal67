# AI usage log for missing PA2 Must requirements

- **Date** 2026-12-22
- **Phase** PA5 Construction
- **Role** Frontend implementation and testing
- **Tool** Claude Code (Claude Opus)
- **Objective and prompt** Compare the PA deliverables with `main`, then "implement the missing must features except SSO then create pr".

## AI output

- **FR-17** Academic Affairs can define a section's grade components and weights from Courses and sections. Weights must total 100%.
- **FR-26** Courses can be edited, and classrooms can be created and edited, on two new pages under `/sections`.
- **FR-28 / UC-18** Selecting a notification marks it read and opens the related record. The list refreshes every minute while the tab is visible.
- **FR-29** Announcements render Markdown on the student dashboard, in the staff list and in the preview.
- **FR-07, FR-08, FR-21** Idempotency keys no longer depend on `crypto.randomUUID`, which browsers hide on plain HTTP.

## Assumptions to review

- Rubric setup stays with Academic Affairs because the existing API restricts it to `ACADEMIC_STAFF`.
- The rubric form requires a 100% total on every save. The API accepts partial totals.
- Announcement images and raw HTML are shown as text. Only web, mail and in-portal links are active.
- SSO (AC-F01-03) is out of scope and still missing.

## Human review and modifications

Team review is pending.

## Verification

- [x] Frontend unit tests, Svelte diagnostics, lint and production build.
- [x] Rubric, course, classroom, notification and Markdown flows in Microsoft Edge with mocked API responses.
- [ ] The same flows against deployed services.
- [ ] Register, drop and submit a request on a plain HTTP deployment.
