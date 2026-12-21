# Portal67 — Documentation Hub & Mapping (`docs-preview/` → target `docs/`)

> **Project:** Portal67 — Unified Academic & Administrative Web Portal (HCMUS)  
> **Team:** Team 02 — BDD | **Course:** Introduction to Software Engineering (HK1, 2026–2027)  
> **Purpose:** Clean, consolidated documentation hub designed to replace the legacy `docs/` layout once reviewed by the team. Both human readers and AI agents should start here to navigate directly to the authoritative detail file.

---

## 1. Directory Structure Overview

```text
docs-preview/                      # Target layout for docs/ after team review
├── README.md                      # [MASTER] Coordinator & mapping index (this file)
├── backend-gap-analysis.md        # Point-in-time audit: src/backend vs. PA3/PA4 specs
├── design/                        # System design & UI/UX (consolidated & structured)
│   ├── README.md                  # Design coordinator & mapping
│   ├── architecture/              # Target system architecture, OO/Data design, RBAC & APIs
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
├── diagrams/                      # Interactive HTML system & testing/CI diagrams
│   ├── README.md
│   └── portal67-*.html
├── test/                          # Test verification notes & future PA4 deliverables
│   ├── README.md
│   └── student-academics.md
├── management/                    # Weekly status reports (W02–W10)
│   └── weekly/W02..W10-status.docx
├── ai-usage/                      # HCMUS mandatory AI usage logs & template
│   ├── README.md
│   ├── TEMPLATE.md
│   └── *.md, 24127003/*
├── superpowers/                   # CI/testing design specs & implementation plans
│   ├── plans/2026-12-17-testing-ci.md
│   └── specs/2026-12-17-testing-ci-design.md
└── slide/                         # Course reference slides
    └── 08-SE-Software Testing-English.pdf
```

---

## 2. Quick Navigation Map

| What are you looking for? | Coordinator | Detailed Specification |
| :--- | :--- | :--- |
| **System Architecture, C4 (L1–L3), Deployment, Microservices & ADRs** | [design/architecture/README.md](design/architecture/README.md) | [system-and-microservices.md](design/architecture/system-and-microservices.md) |
| **OO Design (Class, State, Sequence, Go Interfaces) & ERD/3NF/BCNF** | [design/architecture/README.md](design/architecture/README.md) | [domain-and-data-model.md](design/architecture/domain-and-data-model.md) |
| **RBAC, Business Rules, API Endpoint Catalogue & Traceability** | [design/architecture/README.md](design/architecture/README.md) | [api-and-rbac-spec.md](design/architecture/api-and-rbac-spec.md) |
| **Backend vs. PA3/PA4 Gap Analysis** | *(Top-level)* | [backend-gap-analysis.md](backend-gap-analysis.md) |
| **UX Strategy, Screen Flows (`U01–A06`) & Components (`C01–C19`)** | [design/ui-ux/README.md](design/ui-ux/README.md) | [portal67-experience-design.md](design/ui-ux/portal67-experience-design.md) & [portal67-pages-and-flows.md](design/ui-ux/portal67-pages-and-flows.md) |
| **Interactive Architecture & CI Diagrams** | [diagrams/README.md](diagrams/README.md) | `diagrams/portal67-*.html` |
| **Test Verification Notes & PA4 Deliverables** | [test/README.md](test/README.md) | [student-academics.md](test/student-academics.md) |
| **Weekly Progress Reports (`W02`–`W10`)** | *(Direct folder)* | [management/weekly/](management/weekly/) |
| **Member AI Usage Logs** | [ai-usage/README.md](ai-usage/README.md) | [ai-usage/TEMPLATE.md](ai-usage/TEMPLATE.md) |
| **Testing & CI Specs / Plans** | *(Direct folder)* | [superpowers/specs/2026-12-17-testing-ci-design.md](superpowers/specs/2026-12-17-testing-ci-design.md) & [superpowers/plans/2026-12-17-testing-ci.md](superpowers/plans/2026-12-17-testing-ci.md) |

---

## 3. Consolidation & Migration Mapping

| Previous Path in `docs/` | New Structure in `docs-preview/` | Consolidation Notes |
| :--- | :--- | :--- |
| `docs/design/PA3_System_Design_Specification.md`<br>`docs/design/Portal67_Solution_Architecture.md`<br>`docs/design/system-architecture-spec.md` | `design/architecture/README.md`<br>`design/architecture/system-and-microservices.md`<br>`design/architecture/domain-and-data-model.md`<br>`design/architecture/api-and-rbac-spec.md` | Eliminated cross-file duplication; split into 3 focused, non-overlapping technical specs + 1 coordinator. |
| `docs/backend-gap-analysis.md` | `backend-gap-analysis.md` | Kept at root (point-in-time audit, not target architecture). Translated to English and updated for PR #22/#33. |
| `docs/design/portal67-*.md`<br>`docs/design/portal67-design-reference.html` | `design/ui-ux/README.md`<br>`design/ui-ux/portal67-*.md`<br>`design/ui-ux/portal67-design-reference.html` | Grouped under `design/ui-ux/` with a coordinator `README.md` and navigation breadcrumbs in each file. |
| `docs/design/pa1-*.png` | `design/assets/pa1-*.png` | Grouped PA1 visual artifacts under `assets/`. |
| `docs/diagrams/*` | `diagrams/*` | Copied intact + added `diagrams/README.md` index. |
| `docs/requirements/*` | *(Removed)* | Draft inputs used to write PA2; omitted from `docs-preview/`. |
| `docs/test/*` | `test/*` | Copied intact + added `test/README.md` index. |
| `docs/management/*`, `docs/ai-usage/*`, `docs/superpowers/*` | Same relative paths in `docs-preview/` | Copied intact (`.gitkeep` removed) so `docs-preview/` is self-contained and ready to replace `docs/` after review. |
