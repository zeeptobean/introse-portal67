# AI usage log for Penpot v2 dialogs and overlays

- **Date** 2026-12-21
- **Phase** Construction
- **Role** Frontend development and testing
- **Tool** OpenAI Codex with Penpot MCP
- **Objective and input prompt** Work on missing dialogs and overlays using the Portal67 Prototype v2 boards.

## AI output

- Added a demo account picker using the seeded identifiers. Switching accounts signs out first. Sign-in still requires a password.
- Added registration progress, capacity recovery, drop confirmation and keyboard navigation through section selection. Added class details, grade breakdowns and grade submission checks.
- Shared the student request view between its direct URL and drawer. Added a staff drawer and separate feedback dialogs for information requests and rejections.
- Added filters, teaching section selection, profile suggestions and status messages. Added unit tests for grade readiness and capacity errors.

## Human review and modifications

Team review is pending. No human edits are recorded. The seed file contains two standard students. Teaching permissions depend on the selected section. The request semester filter uses the submission date in campus time because requests have no semester ID. The prototype's sample-only option messages are replaced by functional controls.

## Verification

- [x] Compare overlay states with the live Penpot v2 boards and the existing API contract.
- [x] Run 70 frontend tests and Svelte diagnostics.
- [x] Test the production build in Chromium with intercepted API responses, including cancellation, section changes, registration recovery, grade review and mobile request drawers. Recheck Escape after replacing the section picker shell.
- [ ] Verify deployed authentication, concurrent grade edits and registration capacity changes against the integrated services. Confirm the semester filter convention with the team.
