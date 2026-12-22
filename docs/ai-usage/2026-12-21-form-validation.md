# AI usage log for form validation and suggestions

- **Date** 2026-12-21
- **Phase** Construction
- **Role** Frontend and backend development and testing
- **Tool** OpenAI Codex
- **Objective and prompt** Follow up on the missing lecturer report by checking other forms for incomplete suggestions, incorrect identifiers, input types and validation.

## AI output

- Prioritized exact student IDs and emails in the directory before the 50-row limit. Separated charge and payment semesters, cleared stale student selections and matched the tuition API limits.
- Added section capacity and schedule checks, room availability by size, saved plan selection and handling for unavailable sections.
- Aligned grade appeal times with campus time. Fixed the profile correction reason limit, date input and revision fields.
- Added semester and exam suggestions, carried the selected semester into extension requests and checked certificate expiry against the issue date.

## Human review and modifications

Team review is pending. Test data was synthetic. Browser checks used mocked API responses. Verify directory updates, semester codes, saved plans and request revisions with the deployed services. Semester suggestions allow manual entry for historical codes and unavailable catalogs.

## Verification

- [x] Run the Go suite including split service integration tests and run go vet on the auth package.
- [x] Test a 56-match student search against isolated PostgreSQL and verify the exact ID ranks first.
- [x] Run 76 frontend tests, Svelte diagnostics, the production build and source lint. Five existing lint warnings remain in the lecturer route and generated API types.
- [x] Exercise room capacity changes, tuition payloads, campus time, profile corrections, request creation and revisions, and saved plan selection in Chromium with the browser set to New York time.
- [ ] Complete human review and deployed environment checks.
