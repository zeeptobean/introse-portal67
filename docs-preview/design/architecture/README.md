# Architecture & System Design (`docs/design/architecture/`) — Coordinator & Mapping

> Back to [Design Hub (`docs/design/README.md`)](../README.md) | [Documentation Hub (`docs/README.md`)](../../README.md)

This directory consolidates the system architecture, object-oriented design, database design, RBAC, API contracts, and Architecture Decision Records (ADRs) of **Portal67** from three overlapping source files (`PA3_System_Design_Specification.md`, `Portal67_Solution_Architecture.md`, and `system-architecture-spec.md`) into **3 focused, non-overlapping specifications**.

---

## 1. Detailed Specifications

| File | Scope & Contents | When to read |
| :--- | :--- | :--- |
| [system-and-microservices.md](system-and-microservices.md) | Architectural style & trade-off matrix, bounded contexts, C4 Model (Levels 1–3), deployment topology, HCMUS multi-track academic model, service responsibilities, API gateway, DB strategy, and full `ADR-001`–`ADR-008`. | Understanding overall architecture, Docker/Redis/PostgreSQL topology, or technology rationale (ADRs). |
| [domain-and-data-model.md](domain-and-data-model.md) | OO domain model (class diagram), state machines (grade sheet, document request, grade appeal), sequence diagrams, Go interfaces & design patterns, ERD, table specs, normalization (1NF $\rightarrow$ 3NF $\rightarrow$ BCNF), indexing, and data ownership. | Designing or modifying database schemas, implementing Go domain services, or checking state lifecycles. |
| [api-and-rbac-spec.md](api-and-rbac-spec.md) | Identity model, role catalogue & RBAC permission matrix, business rules, API conventions, endpoint catalogue, error handling, and bidirectional traceability matrix (`PA2` $\leftrightarrow$ `PA3`). | Implementing API routes, enforcing RBAC permissions, validating business rules, or verifying requirements coverage. |

---

## 2. PA3 Rubric Coverage Mapping

| PA3 Criterion | Weight | Location in Consolidated Structure |
| :--- | :---: | :--- |
| **1. Architecture** (Style, C4 L1–L3, Deployment, ADRs) | 30% | [system-and-microservices.md](system-and-microservices.md) |
| **2. OO Design** (Class, State, Sequence, SOLID, Patterns) | 30% | [domain-and-data-model.md](domain-and-data-model.md) (Part 1) |
| **3. Data Design** (ERD, Tables, 3NF/BCNF, Indexes) | 20% | [domain-and-data-model.md](domain-and-data-model.md) (Part 2) |
| **4. UI/UX Design** (Flows, Screens, WCAG) | 10% | Coordinated in [`../ui-ux/README.md`](../ui-ux/README.md) |
| **5. Consistency & Traceability** (RTM `PA2` $\leftrightarrow$ `PA3`) | 10% | [api-and-rbac-spec.md](api-and-rbac-spec.md) (End of file) |

---

## 3. Architecture Decision Records (`ADR-001` – `ADR-008`) Index

> Full ADR texts are located at the end of [system-and-microservices.md](system-and-microservices.md#appendix-b--proposed-architecture-decision-records-adrs).

| ID | Decision | Key Impact |
| :--- | :--- | :--- |
| **ADR-001** | Domain-aligned microservices in Go behind Nginx API Gateway | 5 independent services (`8081`–`8085`) + `notification-worker` without K8s/Kafka overhead |
| **ADR-002** | PostgreSQL with logical schema isolation & Redis multi-role store | 4 physical schemas (`auth`, `academic`, `registration`, `affairs`; grades in `academic.*`) + Redis 7 |
| **ADR-003** | Stateless short-lived JWT + pre-provisioned accounts + OAuth/SSO | Argon2id password hashing, `Access <= 15m` / `Refresh <= 7d`, local RBAC validation |
| **ADR-004** | Non-blocking advisory timetable conflict detection (`CONFLICT_DETECTED`) | Highlights schedule overlaps in amber without hard-blocking student registration |
| **ADR-005** | *(Supplementary)* Keep Moodle integration out of scope | Keeps scope focused on the unified academic & administrative portal |
| **ADR-006** | *(Supplementary)* Email for contact/login mapping, not primary key | Uses immutable UUID & `MSSV`/`MSCB` so email changes never break academic records |
| **ADR-007** | Atomic seat reservation via Redis Lua + Redis Streams | Sub-10ms seat allocation (`seat_reserve.lua`) & async write-behind/notification fan-out |
| **ADR-008** | Program-track catalog partitioning & Theory–Practice encapsulation | Models HCMUS tracks (`STANDARD` vs. `PROJECT_BASED`) and unified `THEORY`+`PRACTICE` sections |
