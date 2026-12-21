# RBAC, Business Rules, API Catalogue & Traceability

> **Navigation:** [Architecture Hub](README.md) | [Design Hub](../README.md) | [Docs Hub](../../README.md)
> **Consolidated from:** `Portal67_Solution_Architecture.md` (§3, §7, §11) & `PA3_System_Design_Specification.md` (§5).

---

# 1. User Identity, Roles, and Permissions

## 1.1. Identity model: email is not the only identifier

The proposed account identity is based on a verified email address, while the person record uses an institution-specific identifier:

- **Student:** student ID / MSSV.
- **Lecturer or staff member:** staff ID / mã số cán bộ, where available.
- **Login/contact:** verified email address.
- **Internal identifier:** immutable UUID or equivalent primary key.

Do not use the person's full name as a unique identifier. Names are not guaranteed to be unique and can change. Email addresses may also change, so the internal user ID must remain stable.

A suggested separation is:

- `users`: authentication identity and account status.
- `student_profiles`: MSSV and student-specific attributes.
- `staff_profiles`: staff code and staff-specific attributes.
- `user_roles`: role assignments and scope.

Email should be unique within the identity system. MSSV and staff code should be unique within their respective identifier namespaces. The project can use seeded email addresses and demo accounts rather than attempting real institutional account provisioning.

## 1.2. Three primary account groups, with additional scoped roles

The top-level product experience can remain simple:

1. **Student**
2. **Lecturer**
3. **Admin / Academic Affairs**

However, “lecturer” should not imply unrestricted authority. A lecturer may also serve as an academic advisor, head of a department, or an authorized academic-affairs officer. These are additional assignments or permissions, not reasons to create separate accounts.

### Recommended role/permission model

Use **RBAC with scope constraints**:

- **RBAC:** determines which actions a user may perform.
- **Scope:** determines which students, classes, courses, departments, or requests the user may access.
- **Assignment:** records why a user has that scope, such as being assigned to teach a section or advise a cohort.

Examples:

- A lecturer can enter Mathematics scores only for sections they teach and only for authorized grade components.
- A lecturer teaching Mathematics cannot modify Literature scores unless explicitly assigned the corresponding permission and scope.
- An academic advisor can view the academic progress of assigned advisees but cannot automatically edit their grades.
- A head of department can approve certain requests only if the relevant permission has been granted.
- Academic-affairs staff can manage broad academic data according to their assigned duties.
- A system administrator manages technical configuration and accounts but does not automatically receive permission to alter official grades.

## 1.3. Role catalogue

| Role / assignment | Typical scope | Key permissions |
|---|---|---|
| `STUDENT` | Own account and records | View own profile, grades, timetable, tuition overview; register courses; submit requests |
| `LECTURER` | Assigned teaching sections | View assigned class rosters, teaching schedule, enter authorized grades, send class announcements |
| `ACADEMIC_ADVISOR` | Assigned advisees | View assigned students' academic progress; provide advising notes if included |
| `DEPARTMENT_HEAD` | Assigned department | Review/approve explicitly delegated workflows and view department-level reports |
| `ACADEMIC_AFFAIRS` | Assigned faculty/program or broader authorized scope | Manage academic data, review and finalize grades, process academic requests, publish official information |
| `SYSTEM_ADMIN` | Technical system scope | Manage accounts, roles, service configuration, operational logs; no implicit right to alter grades |
| `AUDITOR` (optional) | Read-only audit scope | Review audit records and selected reports without changing business data |

The user interface can present three primary dashboards while the authorization layer supports additional role assignments. A person may hold several assignments at once. If the user switches between work contexts, the UI should make the active context visible.

## 1.4. High-level permission matrix

Legend: **Own** = own records; **Assigned** = explicitly assigned scope; **Manage** = create/update within authorized scope; **Approve** = approve only if assigned; **—** = no default permission.

| Function | Student | Lecturer | Advisor | Academic Affairs | Dept. Head | System Admin |
|---|---|---|---|---|---|---|
| View own profile | Own | Own | Own | Own | Own | Own |
| Edit protected academic fields | — | — | — | Manage | — | — |
| View student profile | Own | Assigned | Assigned advisees | Manage | Department scope | Only as operationally necessary |
| Course catalogue | View | View | View | Manage | View/approve if assigned | — |
| Create course offerings/sections | — | — | — | Manage | Approve if assigned | — |
| Course registration | Own | View assigned roster | View advisees | Manage exceptions | Approve exceptions if assigned | — |
| View timetable | Own | Assigned | Assigned advisees | Manage/publish | Department scope | — |
| Enter grades | — | Assigned sections/components | — | Only if explicitly delegated | Only if explicitly delegated | — |
| Review/finalize grades | — | Submit/view status | — | Approve/finalize if authorized | Approve if delegated | — |
| Change finalized grade | Request only | Submit change request | — | Process under policy | Approve if delegated | — |
| Exam schedule | Own | Assigned | Assigned advisees | Manage/publish | Department scope | — |
| Student document requests | Own | View/act only if assigned | View if relevant | Process/approve | Approve if delegated | — |
| Tuition overview | Own | — | — | Manage within finance scope | Reports if authorized | — |
| Publish announcements | — | Assigned classes | Assigned advisees if allowed | Manage official notices | Department scope | — |
| Account/role management | — | — | — | Limited operational access if delegated | — | Manage |
| Audit logs | — | — | — | Limited business audit scope | If authorized | Operational access |

This matrix is a starting point. The backend must enforce permissions; hiding a button in the frontend is not an authorization control.

---


---

# 2. Business Rules

The authoritative business rules below are synchronized with `T02-PA2.pdf` (§6.3) and `T02-PA3.pdf`.

| ID | Rule | Source |
|---|---|---|
| **BR-01** | **Active Registration Window Required:** Section registration, modification, and dropping are permitted strictly when the registration period assigned to the student's program track (`STANDARD` vs. `PROJECT_BASED`) and cohort is in operational status `OPEN`. | HCMUS Academic Affairs Policy (Decision No. 128/QĐ-KHTN) |
| **BR-02** | **No Duplicate Course Code Enrollment:** A student cannot hold simultaneous active enrollments in multiple sections belonging to the same root course (`course_id`) within the same academic semester, even under different section codes. | MoET Circular 08/2021/TT-BGDĐT, Art. 5 |
| **BR-03** | **Advisory Non-Blocking Timetable Overlaps:** Time slot collisions between newly selected and enrolled sections generate prominent UI warnings (`CONFLICT_DETECTED`) but do not programmatically block registration submission. | HCMUS Academic Advisor Guidance Policy & `ADR-004` |
| **BR-04** | **Hard Section Capacity Enforcement:** Total enrolled students in any section must never exceed `section.max_capacity`. Any concurrent registration attempting to exceed capacity must be rejected immediately. | FIT Classroom & Laboratory Safety Capacity Regulations |
| **BR-05** | **Decoupled Schedule Planning:** Saved schedule plans constructed in the Schedule Planner represent draft advisory combinations; they confer no reserved seat rights or official enrollment claims until officially submitted and committed. | Portal67 Architecture Specification |
| **BR-06** | **Program Track Cohort Isolation:** Standard track students (`STANDARD`) cannot register Project-based sections (`PROJECT_BASED`). Project-based students may only enroll in Standard sections when `is_cross_enrollment_allowed = TRUE` under formal academic petition. | VP Đề án (CTĐA) Training Scheme Regulations & `ADR-008` |
| **BR-07** | **Integrated Theory–Practice Enrollment:** For courses with laboratory components (`has_lab = TRUE`), each course section encapsulates both Theory and Practice lecture/lab schedules. Registering for the section automatically enrolls and schedules both Theory and Practice sessions for that single section without separate or unbundled registration. | FIT Laboratory Training & Course Syllabus Policy & `ADR-008` |
| **BR-08** | **In-Memory Atomic Seat Reservation:** During peak registration periods, seat quotas are reserved atomically via Redis Lua scripts (`seat_reserve.lua`) prior to asynchronous relational persistence, guaranteeing 0 over-allocations without database row lock contention. Seat release on drop becomes available to others only after the relational commit. | High-Concurrency System Design Standards & `ADR-007` |
| **BR-09** | **Standard 10-Point Component Grading Scale:** All continuous and final grade components must be evaluated on a scale of `0.0` to `10.0` with a precision of one decimal place. | MoET Circular 08/2021/TT-BGDĐT, Art. 9 |
| **BR-10** | **Dynamic Assessment Rubric Weighting:** A course's grade composition is defined dynamically via $k$ grade components (`academic.grade_components`). The sum of all active component weights must equal exactly `100%` (`1.00`) prior to grade sheet submission. | FIT Academic Evaluation Framework & `CHG-05` |
| **BR-11** | **Semester and Cumulative GPA Computation:** Semester GPA is calculated as the credit-weighted average of course grades to two decimal places. Cumulative GPA considers only the highest earned grade for retaken courses according to faculty credit regulations. | HCMUS Undergraduate Academic Regulations |
| **BR-12** | **Separation of Grading Duties (Four-Eyes Principle):** Lecturers hold authority only to input and submit section grade sheets (`DRAFT` $\rightarrow$ `SUBMITTED`). Only authorized Academic Affairs personnel hold authority to approve, publish, and finalize official grades (`SUBMITTED` $\rightarrow$ `FINALIZED`) or return sheets to `DRAFT` for correction. | FIT Department Grading Governance Protocol |
| **BR-13** | **Immutability of Finalized Grades & Audit Trail:** A finalized grade sheet cannot be modified via standard update APIs. Any post-finalization grade amendment requires a formal rectification record (`academic.grade_correction_logs`) specifying prior score, new score, justification reason, and approving officer ID. | ISO/IEC 27001 Audit Trail Standards & MoET Inspection Protocol |
| **BR-14** | **Multi-Lecturer Assignment Permissions:** In co-taught sections (`academic.section_lecturers`), co-professors and TAs may enter and update continuous component scores; however, only the designated Primary Lecturer (`role = 'PRIMARY'`) holds permission to lock and submit the completed grade sheet. | FIT Faculty Teaching Assignment Regulations |
| **BR-15** | **Immutable Request State Machine:** Administrative requests adhere to a unidirectional progression: `SUBMITTED` $\rightarrow$ `UNDER_REVIEW` $\rightarrow$ `APPROVED` / `REJECTED` $\rightarrow$ `COMPLETED`. Requests cannot be deleted from the audit ledger once submitted. | HCMUS Student Affairs (Phòng CTSV) Administrative Standard |
| **BR-16** | **Information Revision Cycle:** If an administrative officer marks a request as `REQUIRES_INFORMATION`, the request transitions back to a student-editable state while preserving all historical audit notes and timestamps; student revision returns it to `SUBMITTED`. | Phòng CTSV Administrative Petition Protocol |
| **BR-17** | **Configurable Grade Appeal Window (Phúc khảo):** Grade appeal applications are accepted strictly within the review/appeal window configured and opened by Academic Affairs staff (`opens_at` to `closes_at` in `academic.appeal_windows`) following official grade finalization. | HCMUS Examination Regulations (Quy chế Khảo thí) |
| **BR-18** | **Immutable Student Identifier:** The student ID (`MSSV`) serves as the persistent, immutable institutional key within the academic domain. An account's email may be updated, but `MSSV` cannot be changed. | VNU-HCM Student Identification Standards |
| **BR-19** | **Protected Academic Profile Fields:** Students are forbidden from directly modifying their core academic attributes (`MSSV`, enrolled program track, cohort, admitted major, cumulative credits, or academic status). | HCMUS Academic Affairs Database Integrity Policy |
| **BR-20** | **Pre-Provisioned Accounts & No Public Self-Registration:** As an institutional university portal, Portal67 strictly prohibits public self-registration. All student, lecturer, and administrative staff accounts are pre-provisioned by university administration or synchronized via institutional directories. | HCMUS Information Security & User Identity Policy |

---


---

# 3. API Design Principles and Endpoint Catalogue

These are illustrative Portal67 API endpoints synchronized with `T02-PA2.pdf` and `T02-PA3.pdf`, not existing HCMUS APIs.

## 3.1. API conventions

- Prefix APIs with `/api` (routed by Nginx to the 5 Go services: `/api/auth`, `/api/academic`, `/api/registration`, `/api/grades`, `/api/affairs`).
- Use consistent JSON request/response structures.
- Validate input on the server.
- Return appropriate HTTP status codes.
- Use pagination for list endpoints.
- Include request/correlation IDs in logs.
- Enforce authorization in the owning service.
- Keep OpenAPI definitions in each service.
- Do not expose database table structure as the public API contract.
- Use idempotency or duplicate protection for registration and request submission where appropriate.

## 3.2. Endpoint catalogue

| Service | Endpoint | Purpose |
|---|---|---|
| Auth (`8081`) | `POST /api/auth/login` | Authenticate via institutional ID (`MSSV`/`MSCB`) and password |
| Auth (`8081`) | `GET /api/auth/oauth/callback` | Exchange/verify institutional OAuth/SSO callback |
| Auth (`8081`) | `POST /api/auth/demo-login` | Evaluation/demo login switcher only (`FR-02`) |
| Auth (`8081`) | `GET /api/auth/me` | Return current identity and permitted roles |
| Auth (`8081`) | `GET /api/auth/me/profile` | *(Post-PA3)* Read own private self-declared profile (`PersonalProfile`; version `0` if empty, `Cache-Control: no-store`) |
| Auth (`8081`) | `PUT /api/auth/me/profile` | *(Post-PA3)* Replace own private profile with optimistic concurrency (`version`); returns `409 Conflict` on stale writes |
| Academic (`8082`) | `GET /api/academic/programs` | List degree tracks (`STANDARD` vs. `PROJECT_BASED`) |
| Academic (`8082`) | `GET /api/academic/terms` | List academic terms (2 terms for Standard, 3 trimesters for CTĐA) |
| Academic (`8082`) | `GET /api/academic/classrooms` | List physical classroom inventory across CS1/CS2 |
| Academic (`8082`) | `GET /api/academic/courses` | Search course catalogue (with `has_lab` flag) |
| Academic (`8082`) | `GET /api/academic/sections` | List sections and Theory–Practice schedules |
| Academic (`8082`) | `POST /api/academic/sections/{id}/lecturers` | Assign primary lecturer, co-lecturers, and lab TAs |
| Academic (`8082`) | `GET /api/academic/timetable/mine` | Current user's weekly timetable with CS1/CS2 location details |
| Academic (`8082`) | `GET /api/academic/exams/mine` | Student exam schedule |
| Registration (`8083`) | `GET /api/registration/sections` | Browse track-partitioned catalog & seat availability |
| Registration (`8083`) | `POST /api/registration/sections/register` | Atomic seat reservation (Theory + Practice) via Redis Lua (`202 Accepted` + `operationId`) |
| Registration (`8083`) | `GET /api/registration/operations/{id}` | Poll asynchronous registration operation outcome |
| Registration (`8083`) | `DELETE /api/registration/sections/{id}` | Drop active enrollment and release seat quotas |
| Registration (`8083`) | `POST /api/registration/planner/save` | Persist personal trial timetable drafts |
| Grades (`8084`) | `GET /api/grades/mine` | Current student's finalized grades & GPA |
| Grades (`8084`) | `PUT /api/grades/sections/{id}` | Teaching staff enter/update draft component scores |
| Grades (`8084`) | `POST /api/grades/sections/{id}/submit` | Primary Lecturer locks and submits sheet (`DRAFT` $\rightarrow$ `SUBMITTED`) |
| Grades (`8084`) | `POST /api/grades/sections/{id}/finalize` | Academic Affairs approves and finalizes sheet (`SUBMITTED` $\rightarrow$ `FINALIZED`) |
| Grades (`8084`) | `POST /api/grades/sections/{id}/return` | Academic Affairs returns sheet for correction (`SUBMITTED` $\rightarrow$ `DRAFT`) |
| Grades (`8084`) | `POST /api/grades/corrections` | Request/approve correction of finalized grades (`grade_correction_logs`) |
| Affairs (`8085`) | `GET /api/affairs/requests/mine` | List own document requests & history |
| Affairs (`8085`) | `POST /api/affairs/requests` | Submit a document request, cross-registration petition, or grade review |
| Affairs (`8085`) | `PUT /api/affairs/requests/{id}` | Student supplies clarification for `REQUIRES_INFORMATION` |
| Affairs (`8085`) | `GET /api/affairs/requests/queue` | Staff review queue (`SUBMITTED` / `UNDER_REVIEW`) |
| Affairs (`8085`) | `GET /api/affairs/tuition/mine` | View itemized tuition summary & simulated payment status |
| Affairs (`8085`) | `GET /api/affairs/notifications/mine` | List persistent in-app notifications |
| Affairs (`8085`) | `PATCH /api/affairs/notifications/{id}/read` | Mark an in-app notification as read |

## 3.3. Error handling

Use consistent errors, for example:

```json
{
  "error": {
    "code": "SECTION_CAPACITY_REACHED",
    "message": "This section has no remaining capacity.",
    "requestId": "example-request-id"
  }
}
```

The error message should be useful without leaking private data. A failed registration should not reveal another student's identity or private registration details.

### Implemented Post-PA3 Contract Extensions (`src/backend/openapi/openapi.yaml`)

- **Request templates:** `GET` request templates endpoint now defines a typed array schema with `code` (`RequestType`), `name`, `category`, and `required_evidence` (`attachment: boolean`, `fields: string[]`).
- **Grade sheets (`GradeSheet`):** Extended with `students` (current roster `{ enrollment_id, full_name, institutional_id }` for Academic Affairs review), `bands` (semester conversion bands `{ minimum, letter, points }` in descending score order), and `return_reason` (latest staff feedback when returned to `DRAFT`).
- **Grade appeals:** Component/grade entries include `appeal_closes_at` (`date-time | null`) indicating the active review window deadline.
- **Personal profile (`PersonalProfile`):** Owner-only object `{ version, fields, hidden, custom, photo }` served exclusively via `GET`/`PUT /api/auth/me/profile` with `Cache-Control: no-store` and optimistic locking (`409 Conflict` if version changed).

---


---

# 4. Consistency and Traceability (Weight: 10%)

## 4.1. Bidirectional Traceability Matrix (`FR-01`–`FR-29`, synchronized with `T02-PA3.pdf` §7)

| Req. ID | Use Case | Screen | PA3 Design Elements (Service, Domain/API, Tables) | Acceptance / Test Cases |
| :--- | :--- | :--- | :--- | :--- |
| **FR-01** | `UC-01` | `UI-01` | `auth-service`; `AuthService`; `POST /api/auth/login`, `/api/auth/oauth/callback`; `auth.accounts`, `auth.passwords`, `auth.oauth_identities`, `auth.account_roles` | `AC-F01-01`, `AC-F01-03` |
| **FR-02** | `UC-01` | `UI-01` | `auth-service` demo switcher (`POST /api/auth/demo-login`); `AuthService` | `TC-01`–`TC-04` (PA4) |
| **FR-03** | `UC-01` | All protected | RBAC middleware in shared `pkg/` kernel; Nginx gateway; `auth.roles`, `auth.account_roles` | `AC-F01-02` |
| **FR-04** | `UC-13` | `UI-02` | `academic-service` dashboard aggregation (combining registration, grades, and affairs views) | `AC-F02-01` |
| **FR-05** | `UC-19` | `UI-09` | `academic-service` student profile; `academic.students` | PA4 |
| **FR-06** | `UC-02` | `UI-03` | `academic-service` / `registration-service` catalog; `GET /api/registration/sections`; `academic.sections`, `academic.programs`, `academic.classrooms` | PA4 |
| **FR-07** | `UC-03` | `UI-03` | `registration-service`; `SeatMutationPort` / `RedisSeatEngine` (`seat_reserve.lua`); `POST /api/registration/sections/register`; `SD-01`, `SM-01` | `AC-F03-01`, `AC-F03-02`, `AC-F03-04` |
| **FR-08** | `UC-04` | `UI-03` | `RegistrationService.drop`; `DELETE /api/registration/sections/:id`; `SM-01`, `ADR-007` | PA4 |
| **FR-09** | `UC-03` | `UI-03` | `registration-service`; `RegistrationService.preview`, `ScheduleConflictService.detectConflicts`; `SD-01`, `ADR-004` | `AC-F03-03` |
| **FR-10** | `UC-20` | `UI-03` | `registration-service` planner (`POST /api/registration/planner/save`); Svelte client-side trial-planner; `registration.planner_drafts`, `planner_items` | PA4 |
| **FR-11** | `UC-24` | *(Deferred)* | `academic-service` (specialization preferences) | PA4 |
| **FR-12** | `UC-21` | `UI-03` | `registration-service` cross-enrollment grants; `affairs-service` | PA4 |
| **FR-13** | `UC-05` | `UI-04`, `UI-05` | `academic-service` (`GET /api/academic/timetable/mine`, `/exams/mine`); `registration.enrollments`, `academic.section_schedules`, `academic.exam_schedules` | `AC-F04-01` |
| **FR-14** | `UC-25` | `UI-04` | Client-side `.ics` / print export | PA4 |
| **FR-15** | `UC-09` | `UI-06` | `grades-service` (`GET /api/grades/mine`); `academic.grade_sheets`, `academic.student_grades` | PA4 |
| **FR-16** | `UC-09` | `UI-06` | Client-side GPA What-If calculation | PA4 |
| **FR-17** | `UC-08` | `UI-10`, `UI-11` | `grades-service`; `GradeService.enterScore`, `GradeSheet.setScore`; `PUT /api/grades/sections/:id`; `SM-02` | `AC-F05-01`, `AC-F05-04` |
| **FR-18** | `UC-14` | `UI-10`, `UI-11` | `grades-service`; `GradeService.submitSheet`, `GradeSheet.submit`; `POST /api/grades/sections/:id/submit`; `SD-04`, `SM-02` | `AC-F05-01`, `AC-F05-04` |
| **FR-19** | `UC-15` | `UI-12`, `UI-14` | `grades-service`; `GradeService.finalizeSheet`, `GradeSheet.finalize`, `GpaPolicy`; `POST /api/grades/sections/:id/finalize`; `SD-05`, `SM-02` | `AC-F05-02` |
| **FR-20** | `UC-22` | `UI-14` | `grades-service`; `academic.grade_correction_logs` | `AC-F05-03*` |
| **FR-21** | `UC-10` | `UI-07`, `UI-08` | `affairs-service`; `RequestService.submit`; `POST /api/affairs/requests`; `SD-02`, `SM-03`; `affairs.student_requests`, `revisions`, `attachments` | `AC-F06-01` |
| **FR-22** | `UC-11` | `UI-12`, `UI-13` | `affairs-service`; `RequestService.review`, `AdministrativeRequest.transition`; `GET /api/affairs/requests/queue`; `SD-03`, `SM-03` | `AC-F06-02` |
| **FR-23** | `UC-10`, `UC-11` | `UI-07`, `UI-13` | `affairs-service`; `RequestService.getOwned` / `clarify`, `AdministrativeRequest.supplyInformation`; `PUT /api/affairs/requests/:id`; `SM-03` | `AC-F06-01`, `AC-F06-02` |
| **FR-24** | `UC-23` | `UI-06` | `grades-service` (`academic.appeal_windows`) and `affairs-service` (`affairs.grade_appeals`) | PA4 |
| **FR-25** | `UC-16` | `UI-12`, `UI-16` | `registration-service`; `RegistrationWindow.permits` / `changeState`; `registration.registration_windows` | `AC-F07-01` |
| **FR-26** | `UC-12` | `UI-15` | `academic-service`; `CourseSection.validateForPublish`; `academic.courses`, `sections`, `section_schedules`, `section_lecturers` | PA4 |
| **FR-27** | `UC-06`, `UC-07` | `UI-08`, `UI-18` | `affairs-service`; `TuitionObligation`; `affairs.tuition_invoices`, `tuition_items`, `payment_records` | PA4 |
| **FR-28** | `UC-18`, `UC-11`, `UC-14`–`UC-16` | `UI-02`, `UI-12` | `notification-worker`; Redis Streams (`portal67:events`); `outbox_events`, `affairs.notifications`; `SD-03`–`SD-05` | `AC-F08-01` |
| **FR-29** | `UC-17` | `UI-17`, `UI-02` | `affairs-service`; `affairs.announcements` | PA4 |

---

## 4.2. Requirements Evolution & Refinement Log (PA2 $\rightarrow$ PA3)

The following design decisions record deliberate refinements between the initial PA2 requirements phase and the PA3 detailed design phase (`T02-PA3.pdf` §8 & architectural refinements):

1. **Refinement `CHG-01` — Schedule Conflict Policy Clarified (`FR-09`, `BR-03`):**
   - Formally established in `ADR-004` that time overlaps are treated strictly as **advisory non-blocking warnings** (`CONFLICT_DETECTED`).
2. **Refinement `CHG-02` — Concurrency Protection on Seat Allocation (`FR-07`, `FR-08`, `BR-08`):**
   - Selected in-memory Redis atomic Lua scripts (`seat_reserve.lua` / `seat_release.lua`) coupled with an asynchronous write-behind queue (Redis Streams) committing to `registration.enrollments` in PostgreSQL. Seat release on drop becomes available to others only after the relational commit.
3. **Refinement `CHG-03` — Separation of Duties & Return-for-Correction in Grade Workflow (`FR-18`, `FR-19`, `BR-12`):**
   - Lecturers only transition sheets to `SUBMITTED`. Academic Affairs must review and transition to `FINALIZED` (or return `SUBMITTED` $\rightarrow$ `DRAFT` for correction) before official grades are calculated into student GPAs.
4. **Refinement `CHG-04` — Decoupled Notification Dispatching (`FR-28`):**
   - Moved notification fan-out to an asynchronous background daemon (`notification-worker`) reading Redis Streams (`portal67:events`) and writing to `affairs.notifications`, protecting core academic transactions from transient delivery errors (`UC-18` E1).
5. **Refinement `CHG-05` — Dynamic Assessment Rubric & Strict BCNF Normalization (`FR-13`, `FR-17`, `BR-10`):**
   - Decomposed grading into `academic.grade_components` and `academic.student_grades`, and decoupled weekly meetings into `academic.section_schedules`, achieving **Boyce-Codd Normal Form (BCNF)**.
6. **Refinement `CHG-06` — Decoupling Course Registration into Dedicated Microservice (`registration-service`):**
   - Formally established in `ADR-007` to decouple Course Registration into a standalone microservice (`registration-service` on Port `8083`) with isolated schema (`registration`) to isolate flash-crowd registration spikes (`NFR-15`).
7. **Refinement `CHG-07` — HCMUS Multi-Track Academic Model & Integrated Theory–Practice Scheduling (`FR-06`, `FR-07`, `FR-13`, `BR-06`, `BR-07`):**
   - Formally established in `ADR-008`: segregated term cycles (`STANDARD` 2 terms vs. `PROJECT_BASED` 3 trimesters), unified Theory–Practice section encapsulation, normalized physical classrooms (`CS1_NV_CU` / `CS2_LINH_TRUNG`), and multi-lecturer co-teaching (`academic.section_lecturers`).
8. **PA3 Scope Adjustments (`T02-PA3.pdf` §8):**
   - Deployment fixed to Docker Compose (Kubernetes deferred); `NFR-11` reworded from "100% ACID" to "zero lost or partial records" to align with write-behind persistence; backend fixed to Go; `UI-07` document request types expanded to 14 types; `REQUIRES_INFORMATION` clarification flow fixed to return to `SUBMITTED` (`BR-16`).

---
*End of PA3 System Architecture & Design Specification — Team 02 (BDD)*
