# Student academic pages · December 20, 2026

Base: `frontend@812c1f9`. The student routes use the existing authenticated
OpenAPI client. All browser data in this run came from intercepted API requests.

| Area | PA4 reference | Evidence |
| --- | --- | --- |
| Schedule | TC-16, TC-18 | The grid groups classes that share a period. The API supplies conflict IDs. The week containing the first day of the semester is week one. Days outside the semester are hidden. |
| Exams | F04 in the repository guide | Slots use Vietnam time. Only conflicts reported by the service are flagged. Missing rooms show a pending announcement. |
| Grades | TC-22, TC-24 | The report uses server-provided GPA and credit totals. A missing conversion has a separate message from an ungraded course. These UI checks do not verify the backend calculation or publication workflow. |

## Local checks

From `src/frontend`, run `pnpm test`, `pnpm check` and `pnpm build` after installing the locked dependencies.
On Node 24.18.0, Vite+ passed 23 tests across five files. The production build
completed. Svelte reported no errors and 17 warnings outside the three pages.
The scoped Vite+ check passed for the 19 files in academics, schedule, exams and grades.

## Browser checks

Edge on Windows displayed each page without horizontal overflow at 375, 768
and 1280 pixels. The local fixture used two semesters, two overlapping Monday
classes, two conflicting exams and one graded and one ungraded course.

| Action | Observed |
| --- | --- |
| Move back one week, select Tuesday, then select all days | The empty day and Monday classes were distinguishable. Both class cards retained their overlap warning. |
| Choose a semester with no classes | The empty schedule replaced the previous semester. |
| Return HTTP 500 once on semester change in Exams, then retry | Retry loaded the empty semester. The first semester showed a conflict and an unassigned room. |
| Expand the graded course | Component scores were requested only after expansion using the matching section ID. Zero and missing scores were distinct. |
| Switch to a term with a missing conversion | A GPA warning and an empty course list replaced the previous report. |

The shell requested a missing favicon. Live authentication, cross-service data
and authorization still require a seeded stack. Before integration, compare
the display with the actual enrollment, exam and finalized grade records.
