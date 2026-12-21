# UI/UX Design Package (`docs/design/ui-ux/`) — Coordinator & Mapping

> Back to [Design Hub (`docs/design/README.md`)](../README.md) | [Documentation Hub (`docs/README.md`)](../../README.md)

This package defines the complete product experience, screen flows, component contracts, and validation criteria for the **Portal67** SvelteKit frontend.

---

## 1. Detailed Specifications (Recommended Reading Order)

| Order | File | Scope & Contents |
| :---: | :--- | :--- |
| **1** | [portal67-experience-design.md](portal67-experience-design.md) | **Strategy & Foundations:** Evidence register (`B0–B3`, `I1–I4`), included/deferred scope, user jobs, design decisions (`D01–D10`), navigation shell, visual tokens, and open policies (`O01–O10`). |
| **2** | [portal67-pages-and-flows.md](portal67-pages-and-flows.md) | **Journeys & Screens:** 6 end-to-end journeys (`J01–J06`), per-role screen specs (`U01–U03`, `S01–S10`, `L01–L02`, `A01–A06`), permission design, and shared mutation state model. |
| **3** | [portal67-components.md](portal67-components.md) | **Components & Content:** 19 reusable components (`C01–C19`), state distinctions (loading/error/confirmed/unavailable), microcopy guidelines, and WCAG 2.2 accessibility. |
| **4** | [portal67-design-validation.md](portal67-design-validation.md) | **Coverage & Validation:** `F01–F08` traceability, backend contract vs. design gap analysis, 28 acceptance scenarios (`A01–A28`), and delivery sequence. |
| **5** | [portal67-design-reference.html](portal67-design-reference.html) | **Visual HTML Reference:** Six static annotated screens (Registration, Today, Results, Gradebook, Staff Request Review, Tuition) for browser inspection. |

---

## 2. Journey & Screen Map (`portal67-pages-and-flows.md`)

| Role | Journeys (`J*`) | Screen IDs | Primary Scope |
| :--- | :--- | :--- | :--- |
| **Universal** | — | `U01` – `U03` | Sign in, Account & help, Access & recovery |
| **Student** | `J01`–`J05` | `S01` – `S10` | Today, Registration, Section detail/preview, Class & Exam schedule, Results/GPA, Tuition, Document requests |
| **Lecturer** | `J04` | `L01` – `L02` | My sections, Section gradebook |
| **Administrative Staff** | `J05`–`J06` | `A01` – `A06` | Document request queue & review, Tuition lookup, Record/void payment, Add semester charge |

> **PA2/PA3 Alignment Note:** The `portal67-*.md` files below were authored as the foundational UX specification (25 Oct 2026) using screen IDs `U01–A06` and **PA1** feature IDs (`F01` Registration, `F02` Tuition, `F03` Results, `F04` Scheduling, `F05` Resources, `F06` Documents, `F07` RBAC, `F08` Validation). In the finalized **PA2/PA3/PA4** reports (`T02-PA2.pdf`, `T02-PA3.pdf` §6, `PA4_Section_4_Test_Cases.md`), screens are consolidated as **`UI-01` – `UI-18`** and features follow **PA2 `F01–F08`** (`F01` Auth, `F02` Dashboard, `F03` Registration, `F04` Timetable, `F05` Gradebook, `F06` Requests, `F07` Admin/Tuition, `F08` Notifications):
> - `U01` $\leftrightarrow$ `UI-01` (Sign in) | `U02` $\leftrightarrow$ `UI-09` / Account menu | `U03` $\leftrightarrow$ Access denied
> - `S01` $\leftrightarrow$ `UI-02` (Today) | `S02`–`S03` $\leftrightarrow$ `UI-03` (Registration) | `S04` $\leftrightarrow$ `UI-04` (Schedule) | `S05` $\leftrightarrow$ `UI-05` (Exams) | `S06` $\leftrightarrow$ `UI-06` (Grades) | `S07` $\leftrightarrow$ `UI-08` (Tuition) | `S08`–`S10` $\leftrightarrow$ `UI-07` (Requests)
> - `L01` $\leftrightarrow$ `UI-10` (My teaching) | `L02` $\leftrightarrow$ `UI-11` (Grade entry)
> - `A01`–`A02` $\leftrightarrow$ `UI-13` (Student requests) | `A03`–`A06` $\leftrightarrow$ `UI-18` (Tuition records)
> - Additional PA3 staff screens: `UI-12` (Work queue), `UI-14` (Grade approvals), `UI-15` (Courses & sections), `UI-16` (Registration periods), `UI-17` (Announcements).

---

## 3. Component Quick Map (`C01–C19` in `portal67-components.md`)

| Category | Component IDs | Purpose |
| :--- | :--- | :--- |
| **Shell & Identity** | `C01`, `C02`, `C03`, `C04`, `C05` | Prototype identity, Role shell, Labeled field, Semester selector, Course/Section identity |
| **Academic Workflows** | `C06`, `C07`, `C08`, `C09`, `C19` | Registration state & receipt, Timetable & comparison, Record table, GPA with evidence, Grade editing state |
| **Finance & Requests** | `C10`, `C11` | Tuition reconciliation & ledger, Document type/status/event history |
| **Feedback & Interaction** | `C12`, `C13`, `C14`, `C15`, `C16`, `C17`, `C18` | Contextual exception, Save feedback/uncertain outcome, Form error summary, Read-only summary, Confirmation, Search/filter/sort, Receipt & next step |

---

## 4. Implemented Penpot v2 Workflows & Shared UI (PR #22 / #33)

The `portal67-*.md` documents above preserve the foundational UX spec (25 Oct 2026). As of `main` (`da8c0be`, 21 Dec 2026), the SvelteKit frontend implements these additional screens, drawers, and shared primitives:

- **Shared primitives:** `src/lib/Panel.svelte` (modal dialog and slide-over drawer with `bits-ui` focus trap & `busy` close guard) and `src/lib/Toast.svelte` (auto-dismissing 8s status toast and persistent error alert).
- **Staff Work Queue (`UI-12`):** `src/routes/(app)/(staff)/work/+page.svelte` with `queue.ts` consolidating pending petitions and submitted grade sheets.
- **Grade Review & Student Analytics (`UI-06`, `UI-14`):** `grades/manage/[id]/+page.svelte` for section-level Academic Affairs review (roster + conversion bands); `grades/Summary.svelte`, `grades/Trend.svelte`, and `grades/Appeal.svelte` for student GPA trend, summary, and appeal window submission.
- **Project Catalog & Petitions (`UI-03`):** `register/ProjectCatalog.svelte` with `petitions.ts` supporting project-based track catalog browsing and cross-enrollment petitions.
- **Private Personal Profile (`UI-09`):** `profile/Personal.svelte` connected to `GET`/`PUT /api/auth/me/profile` with optimistic concurrency (`409` reload prompt), field visibility toggles, custom fields, and photo upload.
- **Request Details & Evidence (`UI-07`, `UI-13`):** `requests/RequestDetail.svelte` (reusable drawer/page detail view) and `requests/EvidenceFields.svelte` driven by the typed request templates contract.
