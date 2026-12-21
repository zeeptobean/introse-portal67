# AI usage log for Penpot v2 P1 pages

- **Date** 2026-12-21
- **Role** Frontend development
- **Phase** Construction
- **Tool** OpenAI Codex with Penpot MCP
- **Objective and prompt** Implement the P1 pages using Penpot prototype v2 and open a pull request into `frontend`.

## AI output

- Added a role-specific staff work queue with links to existing review screens and decisions for cross-registration petitions.
- Added the Đề án registration catalog, semester selection, petition submission and approval checks in the catalog and trial planner.
- Added semester summaries, a GPA trend and a classification guide alongside the existing course detail view.
- Added unit tests for staff permissions, registration access and weighted results.

## Human review and modifications

Human review is pending. Check the split between Academic Affairs and Student Affairs and confirm the reference classification bands with the project team. The API accepts a petition reason only. Approval permits a separate registration attempt. The backend uses the highest score for repeated courses and provides semester-specific four-point conversions.

## Verification

- [x] Run frontend lint, Svelte checks, unit tests and a production build.
- [x] Exercise submission, approval, retry, staff review links, access restrictions and grade navigation in Chromium with API fixtures.
- [ ] Verify the full workflow with seeded services and separate student and staff sessions.
