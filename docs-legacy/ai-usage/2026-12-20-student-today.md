# Student Today dashboard

- **Member Name**
- **Student ID**
- **Date** 2026-12-20
- **Tool** Codex

The contributor requested the student Today page. Codex implemented FR-04
on top of the merged frontend, including a student-specific login redirect,
independent panel updates and six unit tests. Separate commits corrected
typed path parameters and formatting in the staff requests merge.

The dashboard uses the backend period mapping and the four-point GPA from
the results API. It displays announcement source as escaped text. Human
review of the dashboard and the separate staff changes remains pending.

## Verification

All 29 frontend tests passed. The production build, Vite+ check and Svelte
type check completed without errors. In Edge, a seeded student signed in
through the Docker gateway and reached Today. All four panel endpoints
returned HTTP 200. With the browser clock set to Monday at 08:00 Vietnam
time, the page showed a class in progress and had no horizontal overflow
at 375, 768 and 1280 pixels. A simulated announcement failure exposed the
retry action while the other three endpoints continued to respond.
