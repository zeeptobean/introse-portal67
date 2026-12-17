# Requirements (`docs/requirements/`) — Index & Mapping

> Back to [Documentation Hub (`docs/README.md`)](../README.md)

This directory contains the Software Requirements Specification (SRS) deliverables for **Portal67** (PA2 phase, synchronized with PA3 v3.0). Original contents are preserved for report writing.

---

## 1. Files

| File | Role | Audience |
| :--- | :--- | :--- |
| [PA2_Requirements_Specification.md](PA2_Requirements_Specification.md) | **Master SRS (v3.0):** Full system context, actor model, functional requirements (`FR-AUTH/STU/REG/TT/GRD/REQ/ADM/NOTIF`), `NFR`, domain rules (`DR-*`), BDD acceptance criteria, RTM, and changelog. | Dev, Architect, QA, BA |
| [PA2_Section_5_Requirements.md](PA2_Section_5_Requirements.md) | **PA2 Report Section 5 Extract:** Formatted to the official HCMUS SE Dept. SRS template (`FR-01`–`FR-29` grouped by `F01–F08`), used for `T02-PA2.pdf` and PA4 test case mapping. | Report authors, QA (PA4) |

---

## 2. Feature Mapping (`F01–F08`) Across Both Files

| Feature ID | Feature Group | `PA2_Section_5_Requirements.md` | `PA2_Requirements_Specification.md` |
| :--- | :--- | :--- | :--- |
| **F01** | Authentication, Identity & Access Control | `FR-01` – `FR-03` | `FR-AUTH-*` |
| **F02** | Student Overview & Academic Profile | `FR-04` – `FR-05` | `FR-STU-*` |
| **F03** | Course & Section Registration, Schedule Planning | `FR-06` – `FR-12` | `FR-REG-*` |
| **F04** | Timetable Visualisation & Scheduling | `FR-13` – `FR-16` | `FR-TT-*` |
| **F05** | Gradebook, Dynamic Evaluation & Auditing | `FR-17` – `FR-20` | `FR-GRD-*` |
| **F06** | Student Affairs, Certifications & Document Workflows | `FR-21` – `FR-24` | `FR-REQ-*` |
| **F07** | Academic Operations, Term Management & Admin | `FR-25` – `FR-27` | `FR-ADM-*` |
| **F08** | Asynchronous Notifications & Announcements | `FR-28` – `FR-29` | `FR-NOTIF-*` |

---

## 3. Cross-References
- **Design Traceability (PA3):** [design/architecture/api-and-rbac-spec.md](../design/architecture/api-and-rbac-spec.md) & [design/architecture/README.md](../design/architecture/README.md)
- **Test Cases (PA4):** [test/PA4_Section_4_Test_Cases.md](../test/PA4_Section_4_Test_Cases.md) (`FR-01`..`FR-29` $\rightarrow$ `TC-01`..`TC-38`)
