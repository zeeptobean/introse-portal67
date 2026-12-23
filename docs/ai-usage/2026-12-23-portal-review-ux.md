# Portal67 UI review

- **Date** 2026-12-23
- **Phase** PA5 construction and verification
- **Role** Frontend and backend development
- **Tool used** OpenAI Codex
- **Objective and prompt** Address review feedback on tuition wording, staff and lecturer timetables, password visibility, sign-in errors, access policy explanations and deferred or retake exam examples.

## AI output summary

- Added color and explicit amount labels across tuition views. The API supplies the semester end date, so the UI identifies it as such.
- Reused the weekly schedule for assigned teaching sections and the academic staff catalog. Staff can filter by room or primary lecturer and open the existing editor.
- Added a password visibility control, generic login failure text, policy explanations and a demo-only migration for two exam sittings.

## Human review and modifications

Human review is pending. Confirm the terminology and role workflows with the team. The staff catalog exposes the primary lecturer, so the staff clash check covers that lecturer and the room. The lecturer view includes all assignments returned by the teaching endpoint. Exam dates describe sections and do not establish eligibility. TC-05 still distinguishes inactive accounts by HTTP status.

## Verification steps

- [x] Run the production build, Svelte diagnostics, 113 frontend tests and Vite+ checks on the staged LF sources. Six existing lint warnings remain.
- [x] Run Go tests and vet using isolated PostgreSQL 18. Exercise the exam projection, enrollment filtering and sign-in error bodies.
- [x] Check the built app in Chromium with mocked API responses, including mobile navigation, the section editor link, tuition credit preview and policy confirmation.
- [ ] Review the deployed Compose stack with Redis and verify the demo dates after event delivery.
