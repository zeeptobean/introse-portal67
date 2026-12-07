# System Architecture, Microservices, C4 & ADRs

> **Navigation:** [Architecture Hub](README.md) | [Design Hub](../README.md) | [Docs Hub](../../README.md)
> **Consolidated from:** `PA3_System_Design_Specification.md` (§1.1–1.5) & `Portal67_Solution_Architecture.md` (§2, §9.3–9.8, Appendix B).

---

# 1. Architectural Design (Weight: 30%)

## 1.1. Architectural Style Justification

Portal67 employs a **Pragmatic Modular Microservices Architecture** deployed via containerization (Docker Compose) fronted by an API Gateway / Reverse Proxy (Nginx).

### Style Decision Matrix

| Architectural Style | Development Velocity | Peak Registration Concurrency | Operational Complexity for Semester Team | Isolation of Sensitive Domains (Grades) | Verdict |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Monolithic MVC** | High | Low (Single DB lock bottleneck) | Lowest | Poor (All modules share single connection pool and memory space) | **Rejected** |
| **Enterprise Microservices** (K8s, Kafka, Istio) | Very Low | Maximum | Extreme (Requires dedicated DevOps overhead, high failure risk) | Excellent | **Rejected (Over-engineering)** |
| **Pragmatic Microservices** (Docker Compose, Nginx, PostgreSQL Schemas) | High | High (Independent scaling of Academic & Registration service) | Moderate (Reproducible via one-command orchestration) | Excellent (Strict schema/service boundaries, independent DB ownership) | **Selected Baseline** |

### 1.1.1. Core Service Decomposition & Bounded Contexts

To balance operational simplicity with strict fault isolation during high-traffic enrollment spikes, the backend is partitioned into **5 independent Go microservices** plus **1 asynchronous background worker** (per `T02-PA3` §3.1, §3.3):

1. **`auth-service` (Port 8081):** Manages pre-provisioned user credentials (`Argon2id` password hashing), Institutional OAuth/SSO callback, Demo Persona Switcher (`/api/auth/demo-login`), and short-lived scoped JWT token issuance (`Access <= 15m`, `Refresh <= 7d`).
2. **`academic-service` (Port 8082):** Manages long-term academic master data: multi-track programs (`STANDARD` vs. `PROJECT_BASED`), academic terms (2-semester vs. 3-semester Trimester), course offerings with Theory–Practice schedules (`sections`, `section_schedules`), physical classroom facilities (`classrooms`), co-teaching assignments (`section_lecturers`), student profiles, and student dashboard aggregation.
3. **`registration-service` (Port 8083):** **Dedicated high-concurrency enrollment engine.** Decoupled to isolate flash-crowd registration spikes. Enforces track/cohort registration windows (`registration_windows`), program-track catalog isolation, atomic seat reservation/release via Redis Lua (`seat_reserve.lua` / `seat_release.lua`), advisory overlap checks (`CONFLICT_DETECTED`), trial planner drafts, and cross-registration petitions.
4. **`grades-service` (Port 8084):** Manages dynamic assessment rubrics (`grade_components`), draft component score entry (`0.0`–`10.0`), Four-Eyes gradebook lifecycle (`DRAFT` $\rightarrow$ `SUBMITTED` by Primary Lecturer $\rightarrow$ `FINALIZED` by Academic Affairs), semester/cumulative GPA calculation, immutable `grade_correction_logs`, and grade appeal windows.
5. **`affairs-service` (Port 8085):** Manages student document requests (`student_requests` state machine + `affairs_uploads` attachments), simulated tuition billing (`tuition_invoices`, `tuition_items`, `payment_records`), targeted announcements (`announcements`), and user notification inbox (`notifications`).
6. **`notification-worker` (Go CLI Daemon):** Asynchronous consumer reading Redis Streams (`portal67:events`) consumer groups to persist queued write-behind enrollment mutations and fan out in-app notifications without blocking synchronous transactions.

---

## 1.2. C4 Model — Level 1: System Context Diagram

The System Context diagram (C4 Level 1) defines the organizational and technical perimeter of **Portal67**, delineating the user personas (Actors) interacting with the platform and the external enterprise systems integrated for authentication, notifications, payments, and storage.

```mermaid
C4Context
    title System Context Diagram (C4 Level 1) — Portal67

    Person(student, "Student", "Undergraduate student across Standard (Chuẩn - 2 semesters/yr) and Project-Based (Đề án / CLC / APCS / VP - 3 semesters/yr) tracks: Course registration with Theory/Practice pairing, weekly schedule, grades, document requests, tuition billing.")
    Person(lecturer, "Lecturer / TA", "Faculty member or Teaching Assistant: Teaching schedule, enrolled student roster, co-teaching & laboratory grade entry, grade sheet submission.")
    Person(staff, "Academic & Administrative Staff", "Faculty/University Officer (Phòng Đào tạo for Standard & VP Đề án / CTĐA for Project-Based tracks): Curriculum offerings, registration control, classroom allocation, grade sheet finalization, student request resolution, tuition tracking.")
    Person(sysadmin, "System Administrator", "Operations & DevOps: Account provisioning, RBAC policy enforcement, audit log inspection, external integration settings.")

    System(portal67, "Portal67 Platform", "Unified academic & administrative web platform integrating course registration, scheduling, grade management, and student affairs workflows.")

    System_Ext(sso, "Institutional Identity Provider (OAuth 2.0 / OIDC)", "External HCMUS OAuth 2.0 / OIDC Single Sign-On service verifying pre-provisioned institutional accounts.")

    Rel(student, portal67, "Browses courses, registers/drops sections, plans schedules, views grades & tuition, submits requests", "HTTPS")
    Rel(lecturer, portal67, "Enters component scores and submits section grade sheets", "HTTPS")
    Rel(staff, portal67, "Configures offerings & windows, finalizes grades, reviews requests, updates simulated payments, publishes announcements", "HTTPS")
    Rel(sysadmin, portal67, "Provisions accounts, maintains RBAC policies, inspects audit logs", "HTTPS")

    Rel(portal67, sso, "Authenticates institutional accounts via OAuth/SSO callback", "HTTPS / OAuth 2.0")
```

> **PA1 $\rightarrow$ PA2/PA3 Scope Alignment (`T02-PA3` §3.2):** Compared to the preliminary PA1 context diagram, *Payment Gateway* was removed (tuition management is scoped to simulated payment records with no external banking integration per `FR-27`), and *Email Service* was replaced by Portal67's internal real-time In-App Notification subsystem (`FR-28`, `UC-18`).

---

### 1.2.1. System Actors & User Personas Matrix

The system enforces clear boundaries across 4 user actor groups with distinct privileges, interaction channels, and domain responsibilities (strictly aligned with the PA2 baseline):

| Actor | Classification | Core Roles & Operational Responsibilities | Interaction Channel | Relevant PA2 Requirements |
| :--- | :--- | :--- | :--- | :--- |
| **Student** | End User (Internal) | <ul><li>Browse and register/drop course sections during open registration windows according to program track (**Standard / Chuẩn** with 2 semesters/yr vs. **Project-Based / Đề án** with 3 semesters/yr).</li><li>Enroll in course sections with integrated Theory and Practice schedules for courses requiring laboratory components.</li><li>Inspect weekly visual schedule grid, examination schedules, seat numbers, physical classrooms, and campus locations (CS1 Nguyễn Văn Cừ / CS2 Linh Trung).</li><li>View semester and cumulative GPA; simulate prospective grades with the What-If GPA Forecaster.</li><li>Submit formal administrative petitions: cross-enrollment requests, enrollment verification, military deferment, grade appeals, and tuition extension.</li><li>View itemized tuition statements and simulated payment status.</li></ul> | Web Browser (Desktop / Tablet / Mobile) | `FR-04`–`FR-16`, `FR-21`, `FR-23`, `FR-24`, `FR-27` |
| **Lecturer / TA** | End User (Faculty) | <ul><li>Inspect assigned teaching timetables and enrolled student rosters for assigned Theory and Practical sessions.</li><li>Support co-teaching configurations ($\ge 1$ lecturer/TA per section) with primary and assistant roles.</li><li>Input and edit continuous assessment components (`0.0`–`10.0`).</li><li>Lock and submit finalized section grade sheets to Academic Affairs (`DRAFT` $\rightarrow$ `SUBMITTED`, Primary Lecturer only per `BR-14`).</li></ul> | Web Browser (Desktop / Laptop) | `FR-13`, `FR-17`, `FR-18`, `FR-20` |
| **Academic & Administrative Staff** (`ACADEMIC_STAFF` / `AFFAIRS_STAFF`) | Domain Administrator & Officer | <ul><li>**Phòng Đào tạo (PĐT) / VP Đề án (CTĐA):** Configure academic terms, offerings, track/cohort registration windows (`FR-25`), and CS1/CS2 room allocations (`FR-26`).</li><li>Review, approve, and officially publish submitted grade sheets (`SUBMITTED` $\rightarrow$ `FINALIZED`, `FR-19`) and adjudicate grade rectification requests (`FR-20`).</li><li>Process incoming student administrative requests (enrollment verification, military deferment, transcript, tuition extension, `FR-22`), update simulated tuition records (`FR-27`), and publish announcements (`FR-29`).</li></ul> | Web Browser (Administrative Console) | `FR-19`, `FR-20`, `FR-22`, `FR-25`–`FR-29` |
| **System Administrator** (`SYSTEM_ADMIN`) | Technical Operator | <ul><li>Manage pre-provisioned user accounts and credentials; configure Demo Persona Switcher accounts (`FR-02`) for evaluation.</li><li>Maintain Role-Based Access Control (RBAC) policies (`FR-03`) and security parameters.</li><li>Monitor immutable system audit logs to detect unauthorized or anomalous access.</li></ul> | Web Browser (Dedicated Admin Console) | `FR-01`–`FR-03` |

---

### 1.2.2. External System Integration Specification

Portal67 integrates with external systems to eliminate manual paperwork and automate essential institutional workflows:

| External System | Integration Purpose | Protocol & Security | Data Flow Direction | Data Payload | Fallback Strategy |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **Institutional Identity Provider (OAuth 2.0 / OIDC)** | Optional external OAuth 2.0 / OIDC authentication for pre-provisioned university accounts (`@fit.hcmus.edu.vn`, `@student.hcmus.edu.vn`). | OAuth 2.0 / OpenID Connect (HTTPS / TLS) | Bidirectional | Authorization Code $\rightarrow$ ID Token (mapped to pre-provisioned `auth.accounts` via `auth.oauth_identities`). | Fallback to pre-provisioned institutional ID (`MSSV`/`MSCB`) + password login and Demo Persona Switcher (`FR-02`) for offline evaluation. |

---

### 1.2.3. System Boundary & Scope Definition (In-Scope vs. Out-of-Scope)

To establish an audit-proof architectural baseline and manage project scope under the course timeline, system responsibilities are delineated below:

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                SYSTEM BOUNDARY: PORTAL67                               │
│                                                                                        │
│   IN-SCOPE (Managed directly within the Portal67 codebase & deployment)                │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │ • Unified Single-Page Application for all 4 user roles (SvelteKit + Tailwind)  │   │
│   │ • API Gateway reverse proxy, rate limiting & RBAC token routing (Nginx)        │   │
│   │ • 5 Core Services: Auth, Academic, Registration, Grades, Affairs + Async Worker      │   │
│   │ • Concurrency-safe course enrollment with ACID guarantees & Redis lock storage │   │
│   │ • Closed-loop grading lifecycle (Lecturer draft -> submit -> Academic review)  │   │
│   │ • Administrative student document request processing and tuition tracking      │   │
│   │ • Dedicated persistent datastores (PostgreSQL schema isolation & Redis cache)  │   │
│   └────────────────────────────────────────────────────────────────────────────────┘   │
└────────────────────────────────────────┬───────────────────────────────────────────────┘
                                         │ Standardized Integration Interfaces
                                         ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│   OUT-OF-SCOPE (External third-party systems & campus infrastructure)                  │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │ • Core Banking & National Interbank Settlement Switches (NAPAS / State Bank)   │   │
│   │ • Central Campus E-learning / LMS Moodle (assignment submissions, courseware)  │   │
│   │ • Central University Library System (ILS - deferred to future roadmap phases)  │   │
│   │ • Physical campus networking infrastructure, hardware firewalls, and hardware  │   │
│   └────────────────────────────────────────────────────────────────────────────────┘   │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

---

### 1.2.4. Architectural Context Principles

1. **Security Perimeter at API Gateway:**
   * All client requests from browsers terminate at the API Gateway (Nginx). Nginx enforces TLS termination, generates unique `X-Request-ID` headers for distributed request tracing, and applies rate limiting to safeguard registration endpoints from brute-force spikes during peak enrollment windows.
2. **Asynchronous Decoupling for Side Effects:**
   * Resource-intensive and lifecycle side effects (such as in-app notification fan-out and write-behind enrollment persistence) are decoupled from the synchronous HTTP request-response cycle via Redis Streams (`portal67:events`) and the Go `notification-worker`.
3. **Self-Contained Evaluation Capability:**
   * Although designed to support institutional OAuth/SSO, the architecture incorporates local pre-provisioned credentials, Demo Persona Switcher (`FR-02`), simulated tuition records (`FR-27`), and local persistent Docker volumes (`affairs_uploads`). This guarantees that evaluators can launch and test the entire system with zero external network dependencies via `docker compose up -d` in $\le 60\text{s}$ (`NFR-14`).

---

## 1.3. C4 Model — Level 2: Container Diagram

```mermaid
C4Container
    title Container Diagram (C4 Level 2) — Portal67 Application Containers

    Person(user, "Portal User", "Student, Lecturer, Academic & Administrative Staff, Admin")

    Container(frontend, "Web Application", "Svelte, Tailwind CSS, TypeScript", "Renders role-specific views (UI-01 to UI-18), manages JWT refresh lifecycle, and performs client-side .ics export and What-If GPA simulation.")
    Container(gateway, "API Gateway / Reverse Proxy", "Nginx (nginx:alpine)", "Terminates TLS, correlates Request IDs, enforces rate limiting, serves static assets, and routes /api/* to upstream Go services.")

    Container(auth_svc, "Auth Service (:8081)", "Go (net/http / Chi / Gin)", "Handles pre-provisioned login, demo role switcher, OAuth/SSO callback, Argon2id verification, and JWT signing.")
    Container(acad_svc, "Academic Service (:8082)", "Go", "Manages course/section catalogs, Theory-Practice schedules, campus allocations, student profiles, and dashboard aggregation.")
    Container(reg_svc, "Registration Service (:8083)", "Go, Redis Lua", "Manages registration windows, atomic seat reservation/release via Redis Lua, overlap warnings, trial planner, and petitions.")
    Container(grades_svc, "Grades Service (:8084)", "Go", "Manages dynamic rubrics, draft grading, Primary Lecturer submission, Academic Affairs finalization, GPA calculation, and appeals.")
    Container(affairs_svc, "Affairs Service (:8085)", "Go", "Manages document request lifecycle, file uploads, simulated tuition billing, announcements, and notification inbox.")
    Container(bg_worker, "Background Worker", "Go CLI Daemon", "Consumes Redis Streams (portal67:events) for write-behind enrollment persistence and asynchronous in-app notification fan-out.")

    ContainerDb(cache, "In-Memory Engine & Stream Bus", "Redis 7 (redis:7-alpine)", "Atomic Lua seat counters (seat_reserve.lua), Redis Streams event bus, write-behind queue, and catalog TTL cache.")
    ContainerDb(postgres, "Relational Database", "PostgreSQL 16 (Alpine)", "ACID storage across logical domains (auth, academic, registration, affairs; grade tables co-located in academic.*).")

    Rel(user, frontend, "Interacts via browser", "HTTPS")
    Rel(frontend, gateway, "Loads UI and invokes REST APIs", "HTTPS / JSON")

    Rel(gateway, auth_svc, "Routes /api/auth/*", "HTTP")
    Rel(gateway, acad_svc, "Routes /api/academic/*", "HTTP")
    Rel(gateway, reg_svc, "Routes /api/registration/*", "HTTP")
    Rel(gateway, grades_svc, "Routes /api/grades/*", "HTTP")
    Rel(gateway, affairs_svc, "Routes /api/affairs/*", "HTTP")

    Rel(auth_svc, postgres, "Reads/writes auth schema", "TCP/SQL")
    Rel(acad_svc, postgres, "Reads/writes academic schema", "TCP/SQL")
    Rel(acad_svc, cache, "Reads/caches section catalog", "TCP/RESP")
    Rel(reg_svc, cache, "Executes seat_reserve.lua & publishes events", "TCP/RESP")
    Rel(reg_svc, postgres, "Reads windows/enrollments & reconciles records", "TCP/SQL")
    Rel(grades_svc, postgres, "Reads/writes grade tables & correction logs", "TCP/SQL")
    Rel(grades_svc, cache, "Publishes GradeFinalizedEvent", "TCP/RESP")
    Rel(affairs_svc, postgres, "Reads/writes affairs schema", "TCP/SQL")
    Rel(affairs_svc, cache, "Publishes RequestStatusChangedEvent", "TCP/RESP")
    Rel(bg_worker, cache, "Consumes Streams (XREADGROUP)", "TCP/RESP")
    Rel(bg_worker, postgres, "Commits write-behind enrollments & inserts notifications", "TCP/SQL")
```

---

## 1.4. C4 Model — Level 3: Component Diagram (Course Registration Service)

The Component Diagram (C4 Level 3) details the internal architecture of the standalone **Course Registration Service**, engineered specifically to withstand peak flash-crowd concurrency without database server starvation:

```mermaid
C4Component
    title Component Diagram (C4 Level 3) — Course Registration Service Architecture

    Container_Boundary(reg_boundary, "Course Registration Service (Go)") {
        Component(router, "HTTP Router & Rate Limiter", "Chi / Gin", "Validates JWT, enforces per-student rate limits (3 req/s), correlates X-Request-ID")
        Component(reg_handler, "Registration Command Handler", "Go Handler", "Translates HTTP JSON requests for section add/drop/planner into domain commands")
        Component(reg_engine, "Registration Domain Engine", "Go Service", "Validates student program cohort eligibility (Standard vs. Project-Based), paired Theory+Practice requirements, duplicate course rules, and max credits ceiling")
        Component(seat_allocator, "Redis Lua Seat Allocator", "Go / Redis Client", "Executes atomic Lua script reserving seats across Theory and paired Practice lab sections (sub-2ms execution, zero DB locks)")
        Component(queue_publisher, "Enrollment Queue Publisher", "Go Event Publisher", "Pushes confirmed seat reservations to Redis Streams buffer")
        Component(persist_worker, "Async Persistence Worker", "Go Background Consumer", "Batches confirmed enrollments and commits ACID transactions to PostgreSQL")
        Component(catalog_subscriber, "Catalog Pre-warm Listener", "Go Event Subscriber", "Listens for REGISTRATION_WINDOW_OPENED events to cache course offerings and seat quotas in Redis")
    }

    ContainerDb(redis, "Redis In-Memory Engine", "Redis 7.2", "Atomic seat counters, student enrolled sets, cached course offerings")
    ContainerDb(queue, "Message Queue Buffer", "Redis Streams", "High-throughput asynchronous job buffer")
    ContainerDb(postgres, "Registration DB Schema", "PostgreSQL 16", "Persistent enrollments ledger (registration.enrollments)")

    Rel(router, reg_handler, "Dispatches /api/registration/sections/*")
    Rel(reg_handler, reg_engine, "Executes RegisterSection()")
    Rel(reg_engine, seat_allocator, "Invokes AtomicSeatReserve(sectionId, studentId)")
    Rel(seat_allocator, redis, "Executes EVALSHA check_and_decr.lua", "RESP")
    Rel(reg_engine, queue_publisher, "Enqueues confirmed reservation", "In-Process")
    Rel(queue_publisher, queue, "XADD enrollment_stream", "RESP")
    Rel(queue, persist_worker, "XREADGROUP / batch pull", "RESP")
    Rel(persist_worker, postgres, "INSERT INTO registration.enrollments", "TCP/SQL")
    Rel(catalog_subscriber, redis, "Pre-populates section quotas & catalog", "RESP")
```

---

## 1.5. Deployment Diagram (Physical Container Topology)

```mermaid
C4Deployment
    title Deployment Diagram — Docker Compose Staging Environment

    Deployment_Node(host, "Physical / Virtual Development Host", "Linux / Windows WSL2 (Ubuntu 22.04)") {
        Deployment_Node(docker, "Docker Engine 26.x", "Container Runtime") {
            Deployment_Node(net_frontend, "portal67-edge", "Docker Edge Network") {
                Container(nginx_container, "portal67-nginx", "Nginx:alpine", "Port 80/443 (Web App + Reverse Proxy)")
            }

            Deployment_Node(net_backend, "portal67-internal", "Isolated Bridge Network (No Public Ports)") {
                Container(auth_container, "auth-service", "Go Binary", "Port 8081")
                Container(acad_container, "academic-service", "Go Binary", "Port 8082")
                Container(reg_container, "registration-service", "Go Binary", "Port 8083")
                Container(grades_container, "grades-service", "Go Binary", "Port 8084")
                Container(affairs_container, "affairs-service", "Go Binary", "Port 8085")
                Container(worker_container, "notification-worker", "Go Daemon", "Internal Consumer")
                ContainerDb(redis_container, "portal67-redis", "Redis 7 Alpine", "Port 6379 (AOF)")
                ContainerDb(postgres_container, "portal67-postgres", "PostgreSQL 16 Alpine", "Port 5432")
            }
        }
        
        ContainerDb(disk_vol, "Persistent Docker Volumes", "Local Filesystem", "pg_data, redis_data, affairs_uploads")
    }

    Rel(nginx_container, auth_container, "Forwards /api/auth", "HTTP:8081")
    Rel(nginx_container, acad_container, "Forwards /api/academic", "HTTP:8082")
    Rel(nginx_container, reg_container, "Forwards /api/registration", "HTTP:8083")
    Rel(nginx_container, grades_container, "Forwards /api/grades", "HTTP:8084")
    Rel(nginx_container, affairs_container, "Forwards /api/affairs", "HTTP:8085")

    Rel(reg_container, redis_container, "Lua + Streams", "TCP:6379")
    Rel(acad_container, redis_container, "Catalog cache", "TCP:6379")
    Rel(grades_container, redis_container, "Streams", "TCP:6379")
    Rel(affairs_container, redis_container, "Streams", "TCP:6379")
    Rel(worker_container, redis_container, "Consumer Group", "TCP:6379")
    Rel(auth_container, postgres_container, "SQL (auth)", "TCP:5432")
    Rel(acad_container, postgres_container, "SQL (academic)", "TCP:5432")
    Rel(reg_container, postgres_container, "SQL (registration)", "TCP:5432")
    Rel(grades_container, postgres_container, "SQL (grades/academic)", "TCP:5432")
    Rel(affairs_container, postgres_container, "SQL (affairs)", "TCP:5432")
    Rel(worker_container, postgres_container, "SQL (enrollments & notifications)", "TCP:5432")

    Rel(postgres_container, disk_vol, "Mounts pg_data", "I/O")
    Rel(redis_container, disk_vol, "Mounts redis_data", "I/O")
    Rel(affairs_container, disk_vol, "Mounts affairs_uploads", "I/O")
```

---


---

# 2. HCMUS context and academic-program modeling

## 2.1. Program categories & Multi-Track Academic Separation

HCMUS and the Faculty of Information Technology (FIT) operate under two primary academic tracks with fundamentally distinct operational, administrative, and curriculum schedules:

1. **Chương trình Chuẩn (Đại trà - Standard Track):**
   - **Term Structure:** 2 official semesters per academic year (HK1: Sep–Jan, HK2: Feb–Jun), plus an optional summer semester.
   - **Administrative Unit:** Managed by **Phòng Đào tạo (PĐT)** and Department Academic Affairs officers.
   - **Campus & Seating:** Instruction primarily occurs at **Cơ sở 2 (Linh Trung, TP. Thủ Đức)** during lower-division years; class capacities range from 80 to 150 students.
   - **Financial Mechanism:** Regulated state tuition calculated per credit based on subsidized public rates.

2. **Chương trình Đề án (Project-Based Track - CLC / Tiên tiến APCS / Việt - Pháp):**
   - **Term Structure:** **3 official trimesters per academic year** (HK1: Sep–Dec, HK2: Jan–Apr, **HK3: May–Aug**). HK3 is an integral, mandatory term in the curriculum roadmap rather than an optional summer session.
   - **Administrative Unit:** Managed independently by the **Văn phòng các Chương trình Đào tạo theo Đề án (VP Đề án - CTĐA / OEP)** located within FIT (`ctda.hcmus.edu.vn`).
   - **Campus & Seating:** Instruction takes place centrally at **Cơ sở 1 (227 Nguyễn Văn Cừ, Quận 5)** with air-conditioned classrooms, dedicated computer labs, smaller class sizes (35–50 students), and allocated Teaching Assistants (TAs).
   - **Financial Mechanism:** Financially autonomous tuition model approved under university scheme rates.

### BCNF-Normalized Data Model for Programs and Semesters

To prevent data anomalies and preserve **Boyce-Codd Normal Form (BCNF)** across varying track calendars:

1. **`academic.programs` Entity:**
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `program_code VARCHAR(20) UNIQUE NOT NULL` (e.g. `'CNTT_CHUAN'`, `'KHMT_APCS'`, `'CNTT_CLC'`, `'CNTT_VP'`)
   - `program_name VARCHAR(100) NOT NULL`
   - `program_type VARCHAR(20) NOT NULL CHECK (program_type IN ('STANDARD', 'PROJECT_BASED'))`
   - `total_semesters_per_year SMALLINT NOT NULL CHECK (total_semesters_per_year IN (2, 3))`
   - `managing_unit VARCHAR(50) NOT NULL CHECK (managing_unit IN ('PHONG_DAO_TAO', 'VP_DE_AN'))`

2. **`academic.semesters` Entity:**
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `academic_year VARCHAR(10) NOT NULL` (e.g. `'2026-2027'`)
   - `term_number SMALLINT NOT NULL CHECK (term_number BETWEEN 1 AND 3)`
   - `program_type VARCHAR(20) NOT NULL CHECK (program_type IN ('STANDARD', 'PROJECT_BASED'))`
   - `start_date DATE NOT NULL`
   - `end_date DATE NOT NULL CHECK (end_date > start_date)`
   - `status VARCHAR(15) NOT NULL CHECK (status IN ('UPCOMING', 'ACTIVE', 'COMPLETED'))`
   - *Constraint:* `UNIQUE (academic_year, term_number, program_type)` prevents duplicate term configurations.

3. **`academic.students` Entity:**
   - Holds only `program_id UUID NOT NULL REFERENCES academic.programs(id)`.
   - *Proof of BCNF Compliance:* Bypasses transitive dependencies ($mssv \rightarrow program\_id \rightarrow program\_type$). In `students`, candidate keys are $id$ and $mssv$; in `programs`, candidate keys are $id$ and $program\_code$. Every determinant is a superkey, completely eliminating update anomalies when modifying program characteristics.

## 2.2. Faculty and administrative structure

The application should represent the organizational structure at a level useful for the project:

- University
- Faculty/department
- Academic program
- Cohort or intake year
- Administrative class (if needed)
- Course and course offering
- Lecturer and lecturer assignment

For the project demo, one faculty can be seeded with several program categories. The data model should nevertheless avoid assumptions that all faculties use identical workflows.

## 2.3. Specialization and seminar registration

The system should support a workflow for students who need to select a specialization around the end of the second academic year, as described in the project requirements.

It should also support **special-topic/seminar registration** as a configurable academic activity. These are not necessarily the same as ordinary course registration:

- **Specialization registration:** student submits a preference or ranked choices during an official registration window; authorized staff review and publish the result.
- **Seminar registration:** student selects an available seminar/class/session, subject to the configured capacity and registration window.

The exact timing, selection criteria, ranking, quota, and approval procedure must be configurable because they may vary by program or cohort. Do not hard-code “end of year 2” as an unconditional rule in the database; represent the registration window and eligible cohort as configuration.

---


---

# 3. Service Responsibilities, Gateway & Technology Baseline

## 3.1. Service responsibilities

### Service 1 — Auth & Identity Service (Port 8081)

**Owns:** user identity, verified email, account state, role assignments, permission definitions, authentication sessions/tokens, and evaluation Demo Persona Switcher accounts.

Responsibilities:
- Login and logout.
- Scoped JWT issuance with role claims (`Student`, `Lecturer`, `Staff`, `Admin`).
- Demo Persona Switcher allowing instant persona impersonation for evaluation with zero external dependencies.
- Immutable audit log tracking for credential mutations and security events.

### Service 2 — Academic Management Service (Port 8082)

**Owns:** academic tracks (`academic.programs`), academic terms (`academic.semesters`), courses (`academic.courses`), course offerings and Theory/Practice hierarchies (`academic.sections`), physical classrooms (`academic.classrooms`), multi-lecturer assignments (`academic.section_lecturers`), weekly session schedules (`academic.section_schedules`), dynamic rubrics (`academic.grade_components`), official grade sheets (`academic.grade_sheets`), and student grades (`academic.student_grades`).

Responsibilities:
- Master curriculum catalog management.
- Semester lifecycle management (2 standard terms for Phòng Đào tạo vs. 3 trimesters for VP Đề án - CTĐA).
- Classroom facility inventory management across campus locations (CS1 Nguyễn Văn Cừ vs. CS2 Linh Trung).
- Dynamic assessment rubric configuration and score validations.
- Four-Eyes gradebook approval workflow (`Draft` $\rightarrow$ `Submitted` by Primary Lecturer $\rightarrow$ `Finalized` by Academic Staff).
- Calculation of GPA/CPA and publication to official transcripts.

### Service 3 — Course Registration Service (Port 8083)

**Owns:** registration windows (`registration.registration_windows`), confirmed enrollments (`registration.enrollments`), idempotent operation receipts (`registration.operations`), schedule planner drafts (`registration.planner_drafts`), and in-memory seat quotas.

Responsibilities:
- Track/cohort registration window enforcement (`BR-01`, `FR-25`).
- Sub-10ms atomic seat reservation/release via Redis Lua scripts (`seat_reserve.lua` / `seat_release.lua`), handling bundled Theory + Practice sessions without DB row-lock contention (`BR-07`, `BR-08`, `NFR-02`).
- Advisory timetable conflict detection (`CONFLICT_DETECTED`, `ADR-004`, `BR-03`).
- Trial schedule planner drafts (`FR-10`, `BR-05`) and cross-registration petitions (`FR-12`).

### Service 4 — Grades Service (Port 8084)

**Owns:** section grade sheets (`academic.grade_sheets`), dynamic assessment rubrics (`academic.grade_components`), student component scores (`academic.student_grades`), immutable rectification logs (`academic.grade_correction_logs`), and appeal windows (`academic.appeal_windows`).

Responsibilities:
- Dynamic assessment rubric configuration and score validation (`0.0`–`10.0`, 1 decimal place, weights = 100%, `BR-09`, `BR-10`).
- Four-Eyes gradebook workflow (`DRAFT` $\rightarrow$ `SUBMITTED` by Primary Lecturer $\rightarrow$ `FINALIZED` or returned to `DRAFT` by Academic Affairs, `BR-12`, `BR-14`).
- Semester and cumulative GPA computation (`BR-11`, `FR-15`, `FR-19`) and post-finalization grade rectification (`FR-20`, `BR-13`).

### Service 5 — Student Affairs Service (Port 8085)

**Owns:** administrative student requests (`affairs.student_requests`, `revisions`, `attachments`, `history`), grade appeals (`affairs.grade_appeals`), simulated tuition billing (`affairs.tuition_invoices`, `tuition_items`, `payment_records`), targeted announcements (`affairs.announcements`), and in-app notifications (`affairs.notifications`).

Responsibilities:
- Student request submission, attachment uploads (stored in `affairs_uploads` volume), clarification cycle (`REQUIRES_INFORMATION` $\rightarrow$ `SUBMITTED`), and staff review queue (`FR-21`–`FR-23`, `BR-15`, `BR-16`).
- Simulated tuition obligations and payment record updates/voids (`FR-27`, `UC-06`, `UC-07`).
- Targeted markdown announcements (`FR-29`) and notification inbox reads (`FR-28`).

### Daemon — Background Worker (`notification-worker`)

**Owns:** Redis Streams (`portal67:events`) consumer group processing.

Responsibilities:
- Persists queued write-behind enrollment mutations idempotently to PostgreSQL (`NFR-11`).
- Fans out asynchronous in-app notifications into `affairs.notifications` upon `GradeFinalizedEvent`, `RequestStatusChangedEvent`, and registration window openings (`FR-28`, `AC-F08-01`).

## 3.2. API gateway routing

| Public route | Upstream service | Purpose |
|---|---|---|
| `/api/auth/*` | Auth Service (`8081`) | Authentication, JWT refresh, OAuth/SSO, Demo persona switcher |
| `/api/academic/*` | Academic Service (`8082`) | Catalog, classrooms, sections, schedules, student profile, dashboard |
| `/api/registration/*` | Registration Service (`8083`) | Registration windows, atomic add/drop, operations status, trial planner |
| `/api/grades/*` | Grades Service (`8084`) | Dynamic rubrics, draft grade entry, submit/finalize/return, GPA & rectifications |
| `/api/affairs/*` | Affairs Service (`8085`) | Document requests, grade appeals, simulated tuition, announcements, notifications |

## 3.3. Database strategy

- Single PostgreSQL 16 container orchestrated via Docker Compose (`NFR-14` $\le 60\text{s}$ boot).
- Logical domain isolation across **4 physical schemas** (`auth`, `academic`, `registration`, `affairs`), with gradebook tables (`grade_sheets`, `grade_components`, `student_grades`, `grade_correction_logs`, `appeal_windows`) co-located in `academic.*` per PA2 (`FR-17`, `BR-10`) under table-level privileges (`T02-PA3` §5.1).
- Redis 7 (`redis:7-alpine`) for atomic Lua seat counters, catalog TTL cache, and Redis Streams (`portal67:events`).
- Zero cross-service SQL joins or direct cross-schema mutations in application code; services communicate via REST APIs and Redis Streams.

## 3.4. Cross-service consistency

Microservices do not share one ACID transaction across all services. For the project, use explicit transactional outbox & idempotent consumer workflows:

- Save the business transaction and outbox event intent in the owning service's transaction.
- Relay events to Redis Streams (`portal67:events`).
- Process notifications and write-behind persistence asynchronously via `notification-worker`.
- Retry transient failures idempotently; a notification delivery failure never rolls back a committed academic decision (`UC-18` E1).

## 3.5. Authentication and authorization

### Normal authentication

Portal67 operates strictly as a closed institutional portal with **no public self-registration**. All user accounts (Students, Lecturers, and Administrative Staff) are pre-provisioned by university administration.

Users authenticate through two supported pathways:
1. **Institutional Identifier & Password:** Users log in using their assigned institutional identifier (Student ID `MSSV` for students, Staff ID `MSCB` for faculty and administrative staff) and password via `POST /api/auth/login`.
2. **Institutional OAuth / SSO:** Users authenticate via university Single Sign-On (Central OIDC Identity Provider) via `/api/auth/oauth/callback`. The Auth Service verifies the OAuth assertion and maps the verified identity to the pre-provisioned Portal67 account record.

Do not assume that possession of an institutional account alone proves the user's role. Roles, program tracks, and administrative permissions are authoritatively retrieved from Portal67's database records.

### Demo authentication

A one-click demo-login toolbar can help course evaluators test the system. It should:

- Be enabled only in the demo/development environment.
- Use preconfigured seed accounts and limited sample data.
- Never be enabled in a production deployment.
- Clearly label demo sessions.
- Avoid allowing the user to submit arbitrary role names or generate unrestricted admin tokens.

### JWT considerations

JWT claims can contain a stable user ID and limited identity metadata. Roles/scopes can be included for convenience, but the system must account for revocation and changes to permissions. Do not place sensitive personal data in the token. Each service validates the token and enforces the relevant permission and resource scope.

## 3.6. Technology baseline

| Layer | Proposed technology | Notes |
|---|---|---|
| Frontend | Svelte + TypeScript + Tailwind CSS | Responsive, accessible web app (WCAG 2.1 AA, gzipped bundle $\le 450\text{ KB}$) |
| Gateway | Nginx (`nginx:alpine`) | Single origin reverse proxy, static asset serving, rate limiting, `X-Request-ID` |
| Backend services | Go (`net/http` / Chi / Gin) | 5 independent microservices + 1 background daemon (`notification-worker`) |
| In-Memory Engine | Redis 7 (`redis:7-alpine`) | Atomic Lua seat counters (`seat_reserve.lua`), Redis Streams (`portal67:events`), catalog cache |
| Database | PostgreSQL 16 (Alpine) | Relational ACID storage with isolated schemas (`auth`, `academic`, `registration`, `affairs`) |
| API style | REST + JSON | Scoped Bearer JWT (`Access <= 15m`, `Refresh <= 7d`) |
| Local orchestration | Docker Compose | Clean boot in $\le 60\text{s}$ (`NFR-14`), Kubernetes deferred as future scaling option |
| CI & Testing | GitHub Actions, `go test`, Jest, k6, Playwright | Automated testing, $\ge 70\%$ Go domain coverage (`NFR-13`) |

Technology is a proposed baseline, not a reason to rewrite existing working code. If the team has already committed to another stack, preserve the service boundaries and business rules while adapting the implementation.

---


---

# Appendix B — Architecture Decision Records (ADRs)

> The primary ADRs below (`ADR-001`–`ADR-004`, `ADR-007`, `ADR-008`) are synchronized with `T02-PA3.pdf` (§3.6). `ADR-005` and `ADR-006` are retained as supplementary architectural notes from the solution baseline.

## ADR-001: Domain-Aligned Microservices in Go behind an Nginx API Gateway

**Status:** Accepted

**Context:** Portal67 combines bursty, write-intensive workloads (course registration flash crowds) with steady read/administrative workloads (timetables, gradebooks, document queues). Under `NFR-15`, 100% CPU saturation on registration must cause 0% cascade failure on grade inspection or document submission, while the entire stack must boot in $\le 60\text{s}$ (`NFR-14`).

**Decision:** Implement the backend as five domain-aligned microservices (`auth`, `academic`, `registration`, `grades`, `affairs`) plus an async `notification-worker` written in Go, fronted by an Nginx reverse proxy API gateway serving the Svelte web application and routing `/api/<service>/*`.

**Consequences:**
- Native goroutine concurrency handles $\ge 500\text{ RPS}$ (`NFR-03`) with minimal memory; process isolation satisfies `NFR-15`; static binaries ensure sub-60s Docker Compose startup (`NFR-14`).
- Requires maintaining REST/OpenAPI contracts across 5 services and sharing cross-cutting middleware via `pkg/`.

## ADR-002: PostgreSQL with Logical Schema Isolation and Redis Multi-Role Store

**Status:** Accepted

**Context:** Portal67 requires strict ACID durability for finalized grades, audit trails (`grade_correction_logs`), and administrative ledgers (`NFR-11`), alongside sub-10ms atomic concurrency for seat reservation (`NFR-02`) and decoupled event delivery (`FR-28`), without running five separate database server instances (`NFR-14`).

**Decision:** Use a single PostgreSQL 16 container partitioned into logically isolated schemas (`auth`, `academic`, `registration`, `affairs` — with gradebook tables co-located in `academic.*` per PA2 `FR-17`/`BR-10`), paired with Redis 7 for in-memory seat counters, caching, and Redis Streams messaging.

**Consequences:**
- Enforces service data ownership while preserving ACID transactions and fast startup.
- Cross-domain queries cannot use arbitrary cross-service mutations and instead use API composition or event-driven projections.

## ADR-003: Stateless Short-Lived JWT Authentication with Pre-Provisioned Accounts and Optional Institutional OAuth/SSO

**Status:** Accepted

**Context:** `FR-01`, `FR-03`, and `BR-20` mandate institutional login (`MSSV`/`MSCB` + password or university OAuth/SSO) with no public self-registration, Access Token TTL $\le 15\text{ min}$, Refresh Token TTL $\le 7\text{ days}$ (`NFR-06`), Argon2id/bcrypt password hashing (`NFR-05`), and zero cross-tenant IDOR leaks (`NFR-07`).

**Decision:** Issue cryptographically signed JWTs (`RS256` or `HS256`) containing `sub`, `role`, `student_id`/`staff_id`, `program_track`, and `cohort` claims. Hash local passwords with Argon2id (64 MB, 3 iterations, 2 threads). Enforce RBAC and resource ownership guards in backend middleware on every protected endpoint.

**Consequences:**
- Any microservice validates tokens locally in sub-millisecond time without calling `auth-service`; pre-provisioned credentials and demo switchers work offline.
- Role revocation takes up to 15 minutes unless a lightweight Redis deny-list is checked on sensitive administrative mutations.

## ADR-004: Non-Blocking Advisory Timetable Conflict Detection (`CONFLICT_DETECTED`)

**Status:** Accepted

**Context:** During course registration (`FR-09`, `BR-03`, `AC-F03-03`), students occasionally enroll in overlapping sections (e.g., retake courses or special departmental permissions). Hard-blocking overlapping schedules prevents valid edge-case enrollments, whereas silent acceptance causes accidental timetable collisions.

**Decision:** Evaluate time-slot intersections across all Theory and Practice sessions of a candidate section against the student's active enrollments. When an overlap occurs, return an explicit `CONFLICT_DETECTED` advisory metadata flag rendered as a prominent amber warning banner in the UI while keeping the "Confirm Registration" submission action enabled.

**Consequences:**
- Protects students from accidental schedule clashes while preserving academic flexibility; centralizes interval-overlap logic in `registration-service`.

## ADR-005 *(Supplementary)*: Keep Moodle integration out of scope

**Status:** Accepted

**Context:** This document specifies the Portal only.

**Decision:** No Moodle API client, account mapping, enrolment sync, or grade synchronization will be implemented in the current version.

**Consequences:**
- Reduces scope and dependency risk; Moodle integration can be added later through a separate adapter.

## ADR-006 *(Supplementary)*: Use email for contact/login mapping, not as the primary person key

**Status:** Accepted

**Context:** Students have MSSV; staff have MSCB; names and emails can change.

**Decision:** Use an immutable internal UUID (`auth.accounts.id`) and institutional identifier (`MSSV`/`MSCB`) as stable keys (`BR-18`), keeping email as a mutable contact/OAuth mapping attribute.

**Consequences:**
- Avoids identity ambiguity and supports email changes without rewriting academic records.

## ADR-007: Atomic Seat Reservation via Redis Lua Scripts and Event-Driven Streams

**Status:** Accepted

**Context:** `FR-07`, `FR-08`, `BR-08`, `NFR-02`, and `NFR-04` require atomic seat reservation in $\le 10\text{ms}$ with 0 over-allocations under 50+ concurrent requests for the final seat. Additionally, `FR-28` requires real-time asynchronous notifications upon lifecycle events without risking business transaction rollbacks (`UC-18` E1).

**Decision:** Execute section seat reservations and releases via single-threaded atomic Redis Lua scripts (`seat_reserve.lua` and `seat_release.lua`) that check capacity, prevent duplicate enrollment keys, and decrement/increment remaining seats in one atomic step before durable persistence and publishing domain events to Redis Streams (`portal67:events`).

**Consequences:**
- Guarantees strict linearizability and 0 over-allocations (`NFR-04`) in $< 2\text{ms}$ per Lua execution; Redis Streams consumer groups provide at-least-once delivery for notifications and crash recovery.
- Requires startup cache-warming (`reconcile_seats`) to synchronize PostgreSQL enrollment counts into Redis keys upon container boot and compensating rollback if database persistence fails (`UC-03` E2).

## ADR-008: Program-Track Catalog Partitioning and Unified Theory–Practice Section Encapsulation

**Status:** Accepted

**Context:** At HCMUS, Standard (`STANDARD`) and Project-based (`PROJECT_BASED` / CTĐA) cohorts operate under isolated catalogs and registration windows (`FR-06`, `FR-12`, `FR-25`, `BR-06`), and courses with laboratory components (`has_lab = TRUE`) require students to attend paired Theory and Practice sessions at campuses `CS1` or `CS2` (`FR-07`, `FR-13`, `BR-07`).

**Decision:** Model `academic.sections` as the atomic unit of enrollment (`section_id`), encapsulating one-to-many `academic.section_schedules` (`THEORY` and `PRACTICE` rows with room, building, and `CS1`/`CS2` campus codes) under a single section seat quota, and tag every section and registration window with `target_program_type` / `program_type` (`STANDARD` vs. `PROJECT_BASED`).

**Consequences:**
- Enrolling in or dropping a section atomically books or releases both Theory and Practice slots in a single seat transaction (`AC-F03-01`); cohort isolation is enforced cleanly via indexed predicate filtering (`AC-F03-04`).
- Administrative section configuration (`UC-12`, `UI-15`) requires a nested multi-session form editor to define both Theory and Practice schedules together.

---

**End of document.**
