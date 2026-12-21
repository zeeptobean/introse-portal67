# Portal67 — Documentation Hub & Mapping (`docs/`)

> **Project:** Portal67 — Unified Academic & Administrative Web Portal (HCMUS)  
> **Team:** Team 02 — BDD | **Course:** Introduction to Software Engineering (HK1, 2026–2027)  
> **Purpose:** Master coordinator and mapping index for all technical documentation in `docs/`. Both human readers and AI agents should start here to navigate directly to the authoritative detail file.

---

## 1. Directory Structure Overview

```text
docs/
├── README.md                      # [MASTER] Coordinator & mapping index (this file)
├── design/                        # System design & UI/UX (consolidated & structured)
│   ├── README.md                  # Design coordinator & mapping
│   ├── architecture/              # System architecture, OO/Data design, RBAC & APIs
│   │   ├── README.md              # Architecture coordinator & ADR index
│   │   ├── system-and-microservices.md
│   │   ├── domain-and-data-model.md
│   │   └── api-and-rbac-spec.md
│   ├── ui-ux/                     # Experience design, flows, components & HTML reference
│   │   ├── README.md              # UI/UX coordinator (`J01–J06`, `U01–A06`, `C01–C19`)
│   │   ├── portal67-experience-design.md
│   │   ├── portal67-pages-and-flows.md
│   │   ├── portal67-components.md
│   │   ├── portal67-design-validation.md
│   │   └── portal67-design-reference.html
│   └── assets/                    # Preliminary PA1 visual diagrams & schedules
│       ├── pa1-preliminary-architecture.png
│       ├── pa1-schedule.png
│       └── pa1-wbs.png
├── requirements/                  # PA2 report deliverables (original content preserved)
│   ├── README.md
│   ├── PA2_Requirements_Specification.md
│   └── PA2_Section_5_Requirements.md
├── test/                          # PA4 report deliverables (original content preserved)
│   ├── README.md
│   ├── PA4_Section_4_Test_Cases.md
│   └── T02-PA4.docx
├── slide/                         # Course reference slides
│   └── 08-SE-Software Testing-English.pdf
├── management/                    # [UNCHANGED] Weekly status reports (W02–W08)
└── ai-usage/                      # [UNCHANGED] HCMUS AI usage logs
```

---

## 2. Quick Navigation Map

| What are you looking for? | Coordinator | Detailed Specification |
| :--- | :--- | :--- |
| **System Architecture, C4 (L1–L3), Deployment, Microservices & ADRs** | [design/architecture/README.md](design/architecture/README.md) | [system-and-microservices.md](design/architecture/system-and-microservices.md) |
| **OO Design (Class, State, Sequence, Go Interfaces) & ERD/3NF/BCNF** | [design/architecture/README.md](design/architecture/README.md) | [domain-and-data-model.md](design/architecture/domain-and-data-model.md) |
| **RBAC, Business Rules, API Endpoint Catalogue & Traceability** | [design/architecture/README.md](design/architecture/README.md) | [api-and-rbac-spec.md](design/architecture/api-and-rbac-spec.md) |
| **UX Strategy, Screen Flows (`U01–A06`) & Components (`C01–C19`)** | [design/ui-ux/README.md](design/ui-ux/README.md) | [portal67-experience-design.md](design/ui-ux/portal67-experience-design.md) & [portal67-pages-and-flows.md](design/ui-ux/portal67-pages-and-flows.md) |
| **Software Requirements (PA2 Report)** | [requirements/README.md](requirements/README.md) | [PA2_Requirements_Specification.md](requirements/PA2_Requirements_Specification.md) & [PA2_Section_5_Requirements.md](requirements/PA2_Section_5_Requirements.md) |
| **Test Plan & Test Cases (PA4 Report)** | [test/README.md](test/README.md) | [PA4_Section_4_Test_Cases.md](test/PA4_Section_4_Test_Cases.md) & [T02-PA4.docx](test/T02-PA4.docx) |
| **Weekly Progress Reports (`W02`–`W08`)** | *(Unchanged)* | [`../docs/management/`](../docs/management/) |
| **Member AI Usage Logs** | *(Unchanged)* | [`../docs/ai-usage/README.md`](../docs/ai-usage/README.md) |

---

## 3. Consolidation & Migration Mapping

| Previous Path in `docs/` | New Structure in `docs-preview/` | Consolidation Notes |
| :--- | :--- | :--- |
| `docs/design/PA3_System_Design_Specification.md`<br>`docs/design/Portal67_Solution_Architecture.md`<br>`docs/design/system-architecture-spec.md` | `design/architecture/README.md`<br>`design/architecture/system-and-microservices.md`<br>`design/architecture/domain-and-data-model.md`<br>`design/architecture/api-and-rbac-spec.md` | Eliminated cross-file duplication; split into 3 focused, non-overlapping technical specs + 1 coordinator. |
| `docs/design/portal67-*.md`<br>`docs/design/portal67-design-reference.html` | `design/ui-ux/README.md`<br>`design/ui-ux/portal67-*.md`<br>`design/ui-ux/portal67-design-reference.html` | Grouped under `design/ui-ux/` with a coordinator `README.md` and navigation breadcrumbs in each file. |
| `docs/design/pa1-*.png` | `design/assets/pa1-*.png` | Grouped PA1 visual artifacts under `assets/`. |
| `docs/requirements/*`, `docs/test/*`, `docs/slide/*` | Original content preserved + `README.md` index | Kept intact as report deliverables; indexed via local `README.md` files. |
| `docs/management/*`, `docs/ai-usage/*` | Preserved 100% as-is | Untouched per project requirements. |
