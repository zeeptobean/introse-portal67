# AI Usage Log — UI Batch Fixes & Auto-Schedule Preview

* **Member Name:** Vũ Minh Hiếu (vuhieu0808)
* **Student ID:** 24127003
* **Role:** Developer
* **Phase Gate:** PA5 - Construction
* **Date:** 2026-12-23

---

## Session Details

### Task: Review PRs #59/#63/#64/#68, fix UI issues (#78, #46, #43, #77, profile menu), and add client-side Auto-schedule tab (PR #84)
* **Tool Used:** Antigravity
* **Objective:** Review incoming PRs, resolve student/staff UI bugs into the `fix/ui-batch-fixes` integration branch, build a pure client-side **Auto-schedule** preview tab in `/register`, and address all collaborator review findings.
* **Input Prompt:**
  ```text
  Review PRs 59, 63, 64, 68; create issue #78 for schedule card rowspan height; fix #78, #46, #43 (following schedule_planner reference), #77 (both student & Student Affairs), and profile menu outside-click dismissal; add a client-side Auto-schedule preview tab in /register (PR #84) and resolve all review comments.
  ```
* **AI Output Summary:**
  - Reviewed PRs #59, #63, #64, #68 (all passed CI, no file conflicts).
  - Created issue [#78](https://github.com/zeeptobean/introse-portal67/issues/78) (`bug(schedule): class card does not fill full period rowspan height`).
  - Shipped and verified PRs targeting `fix/ui-batch-fixes`:
    - **PR #79** (`Fixes #78`, merged): `src/frontend/src/routes/(app)/schedule/Week.svelte`, `schedule.ts`, `schedule.test.ts` — full `rowspan` card height, stacked day/date header, `Course list` tab using `/exams` tab CSS, mobile weekday label.
    - **PR #80** (`Fixes #46`, merged): `tuition/+page.svelte`, `exams/Agenda.svelte` — standardized request buttons using shared `secondary` style from `(staff)/staff.ts`.
    - **PR #81** (`Fixes #43`, merged): `register/PlannerPanel.svelte`, `planner.ts`, `planner.test.ts` — vertical `Period 1–12 × Mon–Sun` table, 1-section-per-course radio picker, atomic 50-section cap, hidden enrolled courses preserved on save, explicit multi-section legacy handling, targeted `Register`.
    - **PR #82** (`Fixes #77`, merged): `tuition/+page.svelte`, `tuition/manage/+page.svelte` — `overflow-x-auto`, `table-fixed`, `min-w-*`, `xl:grid-cols-3`, and `[overflow-wrap:anywhere]` for long charges/references.
    - **PR #83** (merged): `(app)/+layout.svelte` — close profile dropdown on outside click, `Escape`, and link navigation.
    - **PR #84** (`feat/auto-schedule-planner`, open): `register/+page.svelte`, `AutoSchedulePanel.svelte`, `scheduler.ts`, `scheduler.test.ts` — pure client-side MRV backtracking solver with forward checking, `maxNodes`/`timeBudgetMs`, `truncated`/`timedOut` notices, `Avoid conflicts with enrolled classes` toggle, `timetableError` handling + retry, `mineRequestId` race guard, live `section`/`timetable` invalidation and grid syncing, `has_lab` & `petition` eligibility checks, 17 passing registration tests.
  - Seeded 17 extra local PostgreSQL demo sections for term `2026-2` (synced into `registration.sections`/`section_schedules`/`section_seats`, without modifying `00002_demo_academics.sql`).
* **Human Review & Modifications (Critical):**
  - **Strengths:** Quickly isolated root causes (e.g., `pnpm 11.1.1` prepending 204 lines to `pnpm-lock.yaml`, `registration` read-model replication gap, Docker Desktop engine 500 error, PowerShell backtick escaping in PR body) and followed `src/frontend/AGENTS.md` (Svelte 5, Tailwind, direct `phosphor-svelte` imports, no nested ternaries).
  - **Limitations / Errors Detected:**
    - Initial implementation of `/schedule` tabs used a custom pill style instead of reusing `/exams`'s underline tab pattern — corrected after review.
    - Initial PR #46 fix created a new emerald `secondaryActionClass` instead of reusing `(staff)/staff.ts`'s existing `secondary` token — reverted and corrected.
    - Initial PR #84 design omitted `existingTimetable` silently, kept enrolled courses hidden even when the conflict toggle was off, and auto-saved plans — refined to add the explicit **Avoid conflicts with enrolled classes** toggle, show all courses when unchecked, and keep the tab purely client-side.
    - Domain assumptions clarified for reviewer comments: standard registration only targets the active semester (term selector is `PROJECT_BASED` only), and opened section codes/lecturers/schedules are treated as fixed in normal university workflows (live lookup kept defensively).
  - **Modifications Applied:** Scoped every PR to its own branch targeting `fix/ui-batch-fixes`, kept `pnpm-lock.yaml` clean, ran `vp check --fix` before pushing, and replied to all collaborator review threads with commit SHAs.
* **Verification Steps:**
  - [x] `vp check --fix` (0 warnings, 0 lint/type errors on touched files).
  - [x] `vp test run` (`register/`: 17/17 passed on PR #84; 11/11 passed on PR #81; `schedule/`: 6/6 passed on PR #79; `exams/`: 6/6 passed on PR #80).
  - [x] `svelte-check`: 0 errors, 0 warnings.
  - [x] Verified GitHub Actions `Frontend / verify` passing on PRs #79, #80, #81, #82, #83, and #84.
  - [x] PR references: #79, #80, #81, #82, #83 (merged), #84 (`44a5bc8`, open).
