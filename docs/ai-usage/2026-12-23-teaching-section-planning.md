# Teaching sections and room assignment

- **Date** 2026-12-23
- **Phase** PA5 construction and verification
- **Role** Frontend development
- **Tool used** OpenAI Codex
- **Objective and prompt** Extend the review fixes with semester and section filters, an explanation of cohort, explicit theory and practice options, and room assignment support.

## AI output summary

- Grouped assigned sections by semester and course. Each section keeps its own gradebook link.
- Added a shortcut for another section of the same course, explained the entry-year restriction and displayed scheduled rooms and periods.
- Exposed the existing course format choices and initialized the required meeting rows. Suggested rooms based on the loaded semester bookings, day, inclusive periods, capacity and lab requirement.

## Human review and modifications

Review is pending. Confirm the suggested room priority with academic staff. Theory meetings prefer regular rooms over computer labs, then the smallest suitable capacity. Selecting a suggestion updates the form. The existing server checks room and teaching staff availability when saving.

## Verification steps

- [x] Run 120 frontend tests, Svelte diagnostics, Vite+ checks and the production build. Three existing lint warnings remain.
- [x] Exercise the built UI in Chromium with mocked responses. Check semester and course changes, separate gradebooks, mobile layout, format selection, duplicate codes, room suggestions, existing bookings and submitted meeting IDs.
- [ ] Confirm concurrent saves and catalog refresh timing in the deployed service stack.
