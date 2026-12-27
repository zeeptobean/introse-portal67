# AI Usage Log

* **Member Name:** Đoàn Quốc Bảo
* **Student ID:** 24127326
* **Role:** PM
* **Phase Gate:** PA5 - Construction
* **Date:** 2026-12-28

---

## Session Details

### Task: Resolve the tuition credit discrepancy for demo student 24120001 (semester 2026-2)
* **Tool Used:** GitHub Copilot (Copilot SDK in VS Code)
* **Objective:** Confirm the cause of the mismatch between Today / My Registrations (7 credits) and the Tuition charge ("Tuition (11 credits)", 8,250,000 VND) and resolve it.
* **Input Prompt:**
  ```text
  check if this issue is resolved  ->  resolve it
  ```
* **AI Output Summary:**
  - Investigated the 2026-2 seed charge in `src/backend/db/seeds/00004_demo_tuition.sql`, the enrollment seed in `src/backend/db/seeds/00002_demo_academics.sql`, the tuition service/store/migration, and the frontend Today/registrations/tuition pages.
  - Confirmed root cause: the 2026-2 seed charge was a stale copy of the 2026-1 figure (11 credits / 8,250,000 VND) even though 2026-2 enrollment for 24120001 is CSC13002 (4 credits) + MTH00003 (3 credits) = 7 credits.
  - Updated the seed: 2026-2 charge is now `Tuition (7 credits)` at 5,250,000 VND (7 × 750,000 VND/credit, consistent with the other seeded charges). Facility fee (500,000 VND) unchanged. 2026-1 charge left as-is (11 credits, matching that term's actual enrollment).
  - Added billing-date provenance in the Tuition page: each charge now renders "Billed <date>" beneath the description, so the bill shows when it was issued.
* **Human Review & Modifications (Critical):**
  - **Strengths:** Traceable root cause (seed/registration mismatch), consistent per-credit rate derived from the other seeded charges, minimal scope.
  - **Limitations / Errors Detected:** Charges are entered by staff, not generated from registration (migration 00004), so a manually-entered charge that intentionally differs from current enrollment (e.g. snapshot, late-added credit) is a legitimate state the UI only explains via the billing date, not by re-deriving credits. Credits are not stored on charges, so the UI does not compute an eligible-credit breakdown; the description is free-form and staff-entered.
  - **Modifications Applied:** None beyond the AI output; the author should re-seed the database to pick up the corrected charge, and should verify the 2026-2 balance math with real services.
* **Verification Steps:**
  - [ ] Re-run the seed locally / against the deployment so the 2026-2 charge reflects 7 credits.
  - [ ] Run the tuition service and frontend tests (`go test ./...` in `src/backend`, `pnpm test` and `pnpm run check` in `src/frontend`). Not run — the `pnpm run check` command was denied during this session.
  - [ ] Confirm on the deployed portal as 24120001 that Today, My registrations and Tuition now agree (7 credits, 5,250,000 VND + 500,000 facility fee, 3,000,000 recorded, 2,750,000 balance).
  - [ ] Commit reference / PR link: [fill in after commit]
