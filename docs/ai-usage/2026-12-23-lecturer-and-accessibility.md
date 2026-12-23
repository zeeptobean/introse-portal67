# Lecturer workflows and accessibility

- **Date** 2026-12-23
- **Phase** PA5 construction and verification
- **Role** Frontend development
- **Tool used** OpenAI Codex
- **Objective and prompt** Address small UI problems in open issues #65, #66, #70 and #71.

## AI output summary

- Used the existing weekly timetable checks to show both affected teaching assignments and their shared periods, including when a course filter hides the other card.
- Extended the empty gradebook fix in #87 with a status announcement and disabled submission. Verified that Save scores stays disabled while grade history and section switching remain available.
- Hid decorative icons, preserved visible labels in timetable and staff actions, and increased contrast for tuition details and registration tabs.
- Added unit and browser coverage. Moved the notification count outside parentheses because axe excludes parenthetical text when comparing the visible badge to the accessible name.

## Human review and modifications

Review is pending. Confirm the conflict wording and try the gradebook with a keyboard. The warnings reflect weekly meetings in the same semester. Demo enrollment, billing and scheduling data are unchanged.

## Verification steps

- [x] Build the frontend and run the 125 frontend tests, Svelte diagnostics, formatting and lint checks. Three existing lint warnings remain.
- [x] Verify the seeded lecturer workflow and keyboard navigation, including controlled responses for unread counts and grade sheet states.
- [x] Run all 36 PA5 role browser checks in Edge against disposable local services. All 15 views passed TC-34 and viewport checks at 375, 768 and 1280 pixels.
- [ ] Confirm the changes with a screen reader on the deployed portal.
