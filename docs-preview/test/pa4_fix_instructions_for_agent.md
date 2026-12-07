# PA4 Revision & Synchronization Instructions (For Agent)

> **Objective:** Fix all inconsistencies, coverage gaps, and internal contradictions in `PA4_Section_4_Test_Cases.md` and synchronize `T02-PA4.docx` (Sections 2.7, 3.1, 3.2, and 5) so that the entire PA4 document strictly aligns with **T02-PA2.pdf** and **T02-PA3.pdf**.
> **Authoritative Baseline:** `T02-PA2.pdf` (requirements, acceptance criteria, business rules, NFRs) + `T02-PA3.pdf` (architecture, 46 PostgreSQL tables, state machines SM-01/02/03, sequence diagrams SD-01..05, UI-01..18, and Section 8 "Changes to the Requirements Since PA2").

---

## PART A: Edits to `PA4_Section_4_Test_Cases.md`

### A.1. Add Missing Test Cases in Section 4.1 (List of Test Cases)

Add the following test cases to close mandatory PA2/PA3/PA4 Exit Criteria coverage gaps (renumber or append IDs cleanly, e.g., `TC-38`..`TC-45`, and update Section 5 Traceability accordingly):

1. **OAuth/SSO Sign-in (`AC-F01-03`, `FR-01`, `UC-01 A1`):**
   - **Title:** `Verify sign-in succeeds via institutional OAuth/SSO callback for pre-provisioned account and rejects unprovisioned identity`
   - **Req. / UC:** `FR-01, BR-20 / UC-01`
   - **Technique:** `Use Case`
   - **Priority:** `High` | **Automated?:** `Yes` (using mock OAuth provider per PA4 `TR-05`)

2. **Cross-Track Cohort Isolation (`AC-F03-04`, `BR-06`, `ADR-008`):**
   - **Title:** `Verify registration rejects Standard student enrolling in Project-based section with 403 Forbidden (BR-06, ADR-008)`
   - **Req. / UC:** `FR-06, FR-07, BR-06 / UC-03`
   - **Technique:** `EP / Security`
   - **Priority:** `High` | **Automated?:** `Yes`

3. **Dynamic Rubric Weight Sum & Return-for-Correction (`BR-10`, `SM-02`, PA3 Change #10):**
   - Expand **`TC-23`** (or add a dedicated TC) to explicitly verify:
     - Submitting a grade sheet fails (`422` / `400`) when active rubric weights do not sum to `100%` (e.g., `90%`, `110%`) or when any enrolled student has a missing score (`BR-10`).
     - Teaching Assistant (`is_primary = FALSE`) is rejected with `403 Forbidden` (`AC-F05-04`).
   - Expand **`TC-24`** (or add a dedicated TC) to explicitly verify:
     - Academic Affairs `Return for correction` transitions `SUBMITTED -> DRAFT` with mandatory comment (`PA3 Change #10`, `SM-02`, `UI-14`), unlocking `UI-11` for the lecturer and notifying them.

4. **Administrative Request Clarification & Completion (`BR-16`, `SM-03`, PA3 Change #9):**
   - Add a test case (or expand `TC-27`) covering:
     - Staff transitions `UNDER_REVIEW -> REQUIRES_INFORMATION` with non-empty reason (`UC-11 A1`).
     - Student submits clarification via `PUT /api/affairs/requests/{id}`, returning status to `SUBMITTED` while preserving prior `affairs.request_history` (`UC-10 A2`, `BR-16`, `PA3 Change #9`).
     - Staff transitions `APPROVED -> COMPLETED` after fulfillment (`UC-11 A2`, `SM-03`).

5. **Missing Measurable NFRs:**
   - **JWT Expiration (`NFR-06`):** Add TC verifying Access Token is rejected (`401`) after `901s` (`> 15 min`) and Refresh Token expires after `> 7 days` (`Automated? = Yes`).
   - **Frontend Bundle & 4G FCP (`NFR-09`):** Add TC verifying gzipped initial JS+CSS bundle `<= 450 KB` and Lighthouse 4G `FCP <= 1.5s` (`Automated? = Yes`).
   - **Microservice Health Endpoints (`NFR-12`):** Add TC verifying `/health` on all 5 Go microservices returns `HTTP 200` in `<= 50 ms` (`Automated? = Yes`).
   - **Split `TC-38` into two separate test cases:**
     - One TC for **`NFR-05`** (Argon2id password hashing: 64MB, 3 iterations, 2 threads — Security).
     - One TC for **`NFR-14`** (Clean `docker compose up -d` startup `<= 60s` — Portability).

---

### A.2. Fix Internal Contradictions Between Section 4.1 and Section 4.2

Ensure **Title**, **Related Req. / UC**, and **Technique** match **100% verbatim** between Table 4.1 and the corresponding specification tables in Section 4.2:

1. **`TC-09`:**
   - Sync Title & Req. between 4.1 and 4.2.5 (`FR-07, BR-07 / UC-03`).
   - Include test data for **both** an ordinary lab course (`CSC10002_01`) and a specialized topic (or remove "specialized topic" from 4.1 if out of scope for `TC-09`).
2. **`TC-12`:**
   - Use consistent terminology (`drop` instead of mixing `cancellation` in 4.1 and `drop` in 4.2.6).
   - Add **`drop_deadline`** boundary checks (`drop_deadline - 1s`, `drop_deadline`) for `DELETE /api/registration/sections/{id}` per PA3 §5.2 (`registration.registration_windows.drop_deadline`).
3. **`TC-15`:**
   - Add the `0 seats left with 50 concurrent requests (0 succeed, 50 receive 409)` case to match PA4 §3.1.
4. **`TC-17`:**
   - Explicitly specify the expected HTTP status code for a valid drop (`200 OK` or `202 Accepted` + poll `COMMITTED`, consistent with PA3 `SD-01` / `UI-03`).
5. **`TC-19`:**
   - Sync Technique in 4.1 and 4.2.12 to `BVA / EP / DT-3`.
6. **`TC-20`:**
   - Replace `deadline` in Table 4.1 with `sheet status` (matching 4.2.13 and PA3 `SM-02`).
   - Fix the status-code mismatch: Title says `403/404/409/400`, but Expected Result has no `409`. Either:
     - Remove `409` from the title (`403/404/400`), **OR**
     - Add a `SUBMITTED` sheet edit / stale `version` check that returns `409 Conflict` (matching PA3 `SD-04` / `SM-02`) while keeping `FINALIZED` returning `403 Forbidden` per `AC-F05-03`.
   - Use consistent section ID format (UUID or section code, not both randomly across `TC-06`, `TC-19`, `TC-20`).
7. **`TC-21`:**
   - **Resolve the `Automated? = Yes` contradiction:** Step 3 in 4.2.14 currently calls `POST .../submit` and `POST .../finalize`, which the note under 4.1 says are **not implemented yet** (`TC-23`, `TC-24` = `No`).
   - **Fix:** Scope `TC-21` strictly to **Draft grade save & idempotent audit logging (`UC-08`, `FR-17`, `DT-3 R7`)** so it stays `Automated? = Yes`. Move the post-finalization GPA verification (`UC-09`, `UC-15`) into **`TC-24`** (which is `No` until finalization is implemented).
   - Sync Title, Req., and Technique between 4.1 and 4.2.14.
8. **`TC-25`:**
   - Note that PA3 §6.2.4 & Change #4 expanded request types to **14 types** (using the 4 PA2 core types as representative valid samples in test data).
9. **`TC-27`:**
   - Add the **concurrent staff decision** scenario (2 staff members decide the same request simultaneously with the same `version`: 1 gets `200 OK`, 1 gets `409 Conflict`), as specified in PA4 §3.2 `DT-4`.
10. **`TC-28` & `TC-29`:**
    - In `TC-28`, remove reference to `grading_closes_at` / `grading boundary dates` (not in PA3 schema) and replace with `opens_at`, `drop_deadline`, `closes_at` (`opens_at < drop_deadline <= closes_at`).
    - In `TC-29`, verify `day_of_week` boundaries as **`2` (Monday) to `8` (Sunday)** (invalid: `1`, `9`), matching PA3 §5.2 `academic.section_schedules` (`CHECK BETWEEN 2 AND 8`).
11. **`TC-30` & `TC-31`:**
    - Add boundary checks for the 5 term balance statuses (`no_charges`, `unpaid`, `partial`, `paid`, `credit`) at `charged - 1`, `charged`, and `charged + 1` VND.

---

### A.3. Prioritize Must-Have Specifications in Section 4.2

- Currently Section 4.2 specifies `TC-30` and `TC-31` (`FR-27` — **Should-have, Medium**) while omitting **`TC-23`** (`FR-18` — **Must-have, High**, `AC-F05-01`, `AC-F05-04`) and **`TC-24`** (`FR-19` — **Must-have, High**, `AC-F05-02`).
- **Action:** Add full Section 4.2 specifications for **`TC-23`** and **`TC-24`** (and optionally `TC-08` or the new `AC-F03-04` cross-track TC). To stay within the 15–20 spec limit, replace `TC-30` and `TC-31` in Section 4.2 (keep them in Table 4.1).

---

### A.4. Clean Up Notes & Formatting for `.docx` Export

- Remove relative Markdown file links (`[T02-PA4.docx](T02-PA4.docx)`, `../../pa/PA2/T02-PA2.pdf`, `../design/architecture/README.md`) or replace them with plain document titles so they do not become broken links when pasted into `T02-PA4.docx`.
- In the automation note mentioning `src/backend/internal/academics/`, clarify that this path reflects the **early modular prototype** prior to full 5-microservice container separation defined in PA3.

---

## PART B: Synchronize `T02-PA4.docx` (Sections 2.7, 3.1, 3.2, 5)

To eliminate contradictions between Section 3 (`T02-PA4.docx`) and Section 4 (`PA4_Section_4_Test_Cases.md`), update `T02-PA4.docx` as follows:

### B.1. Section 2.7 (Defect Reporting Standards)
- Fix the example traceability link: change `(for example, FR-07, UC-03, TC-08)` to **`(for example, FR-07, UC-03, TC-09)`** (since `TC-08` is `FR-06 / UC-02`).

### B.2. Section 3.1 (Equivalence Partitions and Boundary Values)
Update the following rows to match PA2/PA3 and Section 4:
1. **Score entered by a lecturer (`FR-17`, `BR-09`):** Change from "at most two decimal places" (`8.25` accepted) to **at most one decimal place (`0.0` to `10.0`, `NUMERIC(3,1)`)**; boundaries: `-0.1, 0.0, 0.1, 9.9, 10.0, 10.1`; `8.5` accepted, `8.25` rejected.
2. **Time of a grade save (`FR-17`, `BR-13`):** Replace `grading_closes_at` deadline with **`academic.grade_sheets.status`** (`DRAFT` editable; `SUBMITTED` and `FINALIZED` locked).
3. **Term / Registration window setup (`FR-25`):** Replace `grading_closes_at` with **`opens_at`, `drop_deadline`, `closes_at`** (`opens_at <= drop_deadline <= closes_at`, `closes_at > opens_at`).
4. **Course and section setup (`FR-26`):** Change weekday range from `1–7` (`0, 1, 7, 8`) to **`2` (Monday) to `8` (Sunday)** (`1, 2, 8, 9`) per PA3 §5.2.
5. **Sign-in identifier (`FR-01`):** Change "Email at sign-in" to **Institutional identifier (`MSSV`/`MSCB`)** (case/whitespace normalized).
6. **Document request type (`FR-21`):** Update from 3 types (`enrollment_confirmation`, `transcript`, `other`) to the **14 supported request types** in PA3 §6.2.4 (citing `ENROLLMENT_VERIFICATION`, `OFFICIAL_TRANSCRIPT`, `MILITARY_POSTPONEMENT`, `TUITION_EXTENSION` as core samples).
7. **Charge description (`FR-27`):** Change max length from `500` to **`200` characters** (`affairs.tuition_items.description VARCHAR(200)`) and remove `payment note` (not in PA3 schema).

### B.3. Section 3.2 (Decision Tables `DT-1` to `DT-7`)
Update the following rules to match PA2/PA3 and Section 4:
1. **`DT-1` (Register for a section):**
   - `R3` (window not open/closed): change expected HTTP status from `409` to **`403 Forbidden`** (per PA3 `UI-03`).
   - `R7` (timetable conflict): change action from `409 timetable conflict` to **`202 Accepted -> COMMITTED` with non-blocking `CONFLICT_DETECTED` amber advisory** (`BR-03`, `ADR-004`).
   - `R8` (success): change `201 enrolled` to **`202 Accepted` (async `operationId` -> `COMMITTED`)** per PA3 `SD-01` & `UI-03`.
   - Add condition/rule for **Program track eligibility (`BR-06`, `ADR-008`)** returning `403 Forbidden`.
2. **`DT-2` (Drop an enrollment):**
   - `R1` (not owner): change `404` to **`403 Forbidden`** (per `FR-03`, `NFR-07`).
   - `R2` (window closed / past `drop_deadline`): change `409` to **`403 Forbidden`**.
3. **`DT-3` (Save grades):**
   - `C5` / `R5`: change "Grading deadline has not passed" (`409`) to **"Grade sheet is in `DRAFT` status"** (`FINALIZED` returns `403 Forbidden` per `AC-F05-03`; `SUBMITTED` returns `403`/`409` per `SM-02`).
4. **`DT-4` (Decide a document request):**
   - Include `REQUIRES_INFORMATION` transition (`BR-16`, `SM-03`) and `version` optimistic-lock check (`409 Conflict` on stale version).
5. **`DT-5` (Sign in):**
   - Change `Email` to **Institutional identifier (`MSSV`/`MSCB`)**.
   - Change `R2/R3` message to `"invalid identifier or password"`.
   - Change `R5` from `session cookie` + `/api/me` to **JWT `access_token` (`<= 15m`) + `refresh_token` (`<= 7d`) + `/api/auth/me`** (`FR-01`, `ADR-003`).
6. **`DT-6` (Update simulated payment):**
   - Align `R6` with PA3 schema (`affairs.payment_records`): void old payment + create replacement via `replaces_payment_id` (`201 Created`).
7. **`DT-7` (Access by role and ownership):**
   - Change `R2` & `R3` from `404` to **`403 Forbidden`** (with 0 data leaked) to match `FR-03`, `NFR-07`, and `TC-06`.
   - Update route examples from `/api/me/...` and `/api/staff/...` to PA3 routes (`/api/grades/mine`, `/api/affairs/requests/queue`, `/api/registration/sections/...`).

### B.4. Section 5 (Requirements–Test Traceability)
- Populate Section 5 mapping **all 29 Functional Requirements (`FR-01`–`FR-29`)** and **all 15 Non-Functional Requirements (`NFR-01`–`NFR-15`)** + **all 16 Acceptance Criteria (`AC-F01-01`–`AC-F08-01`)** to the final `TC-xx` IDs from Section 4.1.

---

## PART C: Agent Verification Checklist

Before finishing, verify:
- [ ] Every `TC-xx` in Section 4.2 has the **exact same Title, Req./UC, and Technique** as in Section 4.1.
- [ ] Every `Automated? = Yes` test case only calls endpoints/workflows that are automatable (no hidden unimplemented `submit`/`finalize` steps inside a `Yes` case).
- [ ] All 16 Acceptance Criteria (`AC-F01-01` through `AC-F08-01`) are covered by at least one TC.
- [ ] All measurable NFRs (`NFR-01` through `NFR-15`) are mapped to dedicated TCs.
- [ ] Zero contradictions remain between `T02-PA4.docx` Section 3 and `PA4_Section_4_Test_Cases.md` Section 4.