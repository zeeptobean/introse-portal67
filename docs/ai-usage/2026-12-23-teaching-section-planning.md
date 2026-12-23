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

## PR #87 review follow-up

- **Tool and prompt** OpenAI Codex addressed the two findings from manual UI testing on PR #87.
- **Changes** The section editor flags overlapping meetings before room selection, preserves selected rooms while times change and checks times before missing rooms on save. Theory and practice timetable cards now use plain text headers.
- **Verification** Two regression tests reproduced the original issue. All 122 frontend tests, Svelte diagnostics and the production build passed after the fix. Vite+ reported three existing warnings. Chromium with mocked API responses covered adding and removing meetings, shared and adjacent periods, recovery of room selections and plain timetable headers at 390 and 1440 pixels.
- **Human review** Pending reviewer confirmation on the updated branch.

## Teaching schedule layout follow-up

- **Tool and prompt** OpenAI Codex addressed the follow-up comment on PR #87 asking for consistent teaching and student timetable cards, especially for overlapping classes.
- **Changes** Desktop and mobile use one group layout. Two classes that conflict only with each other share a heading with their common periods. More complex and filtered conflicts retain individual warnings. Lecturers see their role on the card and the primary lecturer in class details.
- **Verification** All 125 frontend tests, the production build and Svelte diagnostics passed. Vite+ reported three existing lint warnings. Edge checks with mocked timetable responses covered students, lecturers and academic staff at 375, 768, 1024 and 1280 pixels, including keyboard access to class details and role-specific links. The Monday P1–5 and P3–5 example occupied 313 pixels vertically in both teaching and student views at 1280 pixels.
- **Human review** Pending reviewer confirmation of the layout on the deployed portal.
