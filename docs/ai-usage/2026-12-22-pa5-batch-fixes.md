# AI Usage Log â€” PA5 Batch Fixes

* **Member Name:** LÃª Minh Äá»©c
* **Student ID:** 24127025
* **Role:** Business Analyst
* **Phase Gate:** PA5 - Construction
* **Date:** 2026-12-22

---

## Session Details

### Task: PA5 issue triage, conflict-free bug fixes, and tuition validation tests
* **Tool Used:** Gemini
* **Objective:** Audit open PA5 issues and branch file overlaps, document contract/design constraints, and apply non-overlapping fixes on the `fix/pa5-batch-fixes` integration branch.
* **Input Prompt:**
  ```text
  Check incoming GitHub issues and PR overlaps, resolve conflict-free PA5 bugs, comment on items conflicting with PA rules/contracts, keep track of remaining blocked slices, and verify every commit before merging.
  ```
* **AI Output Summary:**
  - Read-only PowerShell triage scripts checking open issues, PR changed files, CI check-runs, OpenAPI contracts, migrations, and seeds.
  - Targeted backend, OpenAPI, frontend, and unit test changes on `fix/pa5-batch-fixes`:
    ```text
d5a453a fix(lecturer): darken student ID and footer note contrast in gradebook
d9fb63f fix(a11y): hide decorative icons and add sr-only locked-field label
06b4a57 fix(lecturer): keep card CTA spacing and darken empty-state text
033e544 fix(layout): update nav label, Student Affairs header, and icon/badge a11y
11a919c test(tuition): cover charge description rune limit and balance totals
f3afaf3 Merge pull request #63 from zeeptobean/fix/issue-41-sticky-header
d76144a Merge pull request #64 from zeeptobean/fix/issue-44-schedule-period-time
420a609 Merge pull request #59 from zeeptobean/fix/issue-51-grades-alignment
99972ca Merge pull request #68 from zeeptobean/fix/issue-49-editor-scroll
04cce09 refactor(lecturer): reuse shared weightText helper in gradebook (#48)
698f536 fix(lecturer): relabel section switcher and unify heading separator (#56)
4e3cd6f fix(affairs): show Student Affairs in announcement preview (#60)
42af272 fix(a11y): darken lecturer assigned-sections note contrast (#67)
93a6d25 style(profile): wrap ternary copy lines for formatter
3f98af0 fix(ui): show gradebook weights, clarify cumulative GPA, and fix locked profile copy
f31623c docs(openapi): align tuition charge description maxLength to 200
e0a2186 fix(lecturer): update heading, align CTAs, and add page titles
cc20d2a fix(tuition): cap charge description at 200 characters
1d53bfb style(staff): wrap error line in Editor.svelte
efaecdf feat(schedule): show period start time under period number
eed4d8f fix(staff): scroll editor modal body above footer
d88d9fd fix(layout): keep top header sticky on scroll
f4b4122 fix(grades): align score, letter, and points columns
    ```
  - Plain status comments documenting what was changed or why specific items match existing contracts/seeds.
* **Human Review & Modifications (Critical):**
  - **Strengths:** Caught non-obvious branch overlaps, spotted the third `crypto.randomUUID()` caller in `profile/CorrectionModal.svelte`, verified `has_lab` and rubric seed intent against SQL migrations, and reused the shared `weightText` helper from `grades/grades.ts`.
  - **Limitations / Errors Detected:** Earlier PowerShell snippets hit `[id]` wildcard handling (fixed with `-LiteralPath` and `:(literal)`), PowerShell 5.1 array nesting (fixed with explicit unwrapping), an overly broad `{component.name}` replace that also matched `aria-label`, and nested markdown fences in a script draft.
  - **Modifications Applied:** Scoped edits strictly to non-overlapping files, kept commit/log notes focused on what was touched without unnecessary cross-references, and deferred staff rubric setup UI to a follow-up change.
* **Verification Steps:**
  - [x] Verified diffs, line lengths, and file overlaps locally.
  - [x] Ran `gofmt`, `go vet`, and `go test -v ./internal/tuition/...` locally.
  - [x] Verified CI checks (`verify`, `integration`, `e2e`) on `fix/pa5-batch-fixes` before marking ready for review.
  - [x] Branch reference: `fix/pa5-batch-fixes`
