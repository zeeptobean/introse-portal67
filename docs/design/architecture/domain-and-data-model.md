# Object-Oriented Domain Model & Data Design

> **Navigation:** [Architecture Hub](README.md) | [Design Hub](../README.md) | [Docs Hub](../../README.md)
> **Consolidated from:** `PA3_System_Design_Specification.md` (§2–§3) & `Portal67_Solution_Architecture.md` (§8.3, §10.2–10.3).

---

# 1. Object-Oriented Design (Weight: 30%)

## 1.1. Domain Model & Class Diagram

The following class diagram models the core domain entities, relationships, attributes, and operations implemented across the backend domain layer.

```mermaid
classDiagram
    direction TB

    class UserAccount {
        +UUID id
        +String identifier
        +String email
        +Role role
        +Boolean isActive
        +DateTime createdAt
    }

    class PasswordCredential {
        +UUID accountId
        +String passwordHash
        +DateTime updatedAt
        +Int failedAttempts
        +verifyPassword(String plain) Boolean
    }

    class OAuthIdentity {
        +UUID id
        +UUID accountId
        +String provider
        +String providerUserId
        +String providerEmail
        +DateTime linkedAt
    }

    UserAccount "1" -- "0..1" PasswordCredential : has
    UserAccount "1" -- "many" OAuthIdentity : links

    class AcademicProgram {
        +UUID id
        +String programCode
        +String programName
        +ProgramType programType
        +Int totalSemestersPerYear
        +String managingUnit
    }

    class Student {
        +UUID id
        +String mssv
        +String fullName
        +UUID programId
        +Int cohortYear
        +Float cumulativeGPA
        +Int totalCreditsCompleted
        +calculateGPA() Float
        +isEligibleForRegistration() Boolean
    }

    class Lecturer {
        +UUID id
        +String staffCode
        +String fullName
        +String department
        +getAssignedSections(Semester sem) List~Section~
    }

    class Semester {
        +UUID id
        +String academicYear
        +Int termNumber
        +ProgramType programType
        +Date startDate
        +Date endDate
        +String status
    }

    class Classroom {
        +UUID id
        +String roomCode
        +String building
        +Campus campus
        +Int roomCapacity
        +RoomType roomType
    }

    class Course {
        +UUID id
        +String courseCode
        +String courseName
        +Int credits
        +Boolean hasLab
        +List~String~ prerequisites
    }

    class Section {
        +UUID id
        +UUID courseId
        +UUID semesterId
        +String sectionCode
        +SectionType sectionType
        +UUID parentSectionId
        +Int maxCapacity
        +Int currentEnrolled
        +ProgramType targetProgramType
        +Boolean isCrossEnrollmentAllowed
        +hasAvailableSeat() Boolean
        +getSchedules() List~SectionSchedule~
        +getAssignedLecturers() List~SectionLecturer~
    }

    class SectionLecturer {
        +UUID sectionId
        +UUID lecturerId
        +LecturerRole role
        +Boolean isPrimary
        +DateTime assignedAt
    }

    class SectionSchedule {
        +UUID id
        +UUID sectionId
        +UUID classroomId
        +String sessionType
        +Int dayOfWeek
        +Int startPeriod
        +Int endPeriod
        +hasOverlapWith(SectionSchedule other) Boolean
    }

    class Enrollment {
        +UUID id
        +UUID studentId
        +UUID sectionId
        +EnrollmentStatus status
        +DateTime registeredAt
        +drop() Void
    }

    class GradeSheet {
        +UUID id
        +UUID sectionId
        +GradeSheetStatus status
        +DateTime submittedAt
        +DateTime finalizedAt
        +validateTotalWeights() Boolean
        +submitToReview(UUID lecturerId) Void
        +finalize(UUID adminId) Void
    }

    class GradeComponent {
        +UUID id
        +UUID gradeSheetId
        +String componentName
        +Float weightPercentage
        +Float maxScore
        +String description
        +Int displayOrder
    }

    class StudentGrade {
        +UUID id
        +UUID gradeComponentId
        +UUID enrollmentId
        +Float score
        +String notes
        +DateTime updatedAt
        +isPassing(Float passThreshold) Boolean
    }

    UserAccount <|-- Student : specializes
    UserAccount <|-- Lecturer : specializes
    AcademicProgram "1" -- "many" Student : categorizes
    AcademicProgram "1" -- "many" Semester : plans
    Semester "1" -- "many" Section : offers
    Course "1" *-- "many" Section : defines
    Section "1" o-- "0..many" Section : contains_labs
    Section "1" -- "many" SectionLecturer : assigns
    Lecturer "1" -- "many" SectionLecturer : instructs
    Section "1" *-- "many" SectionSchedule : schedules
    Classroom "1" -- "many" SectionSchedule : accommodates
    Student "1" -- "many" Enrollment : participates
    Section "1" -- "many" Enrollment : registers_theory
    Section "0..1" -- "many" Enrollment : registers_lab
    Section "1" -- "1" GradeSheet : records
    GradeSheet "1" *-- "many" GradeComponent : defines
    GradeComponent "1" *-- "many" StudentGrade : receives
    Enrollment "1" -- "many" StudentGrade : evaluated_by
```

> [!NOTE]
> **Domain Entity Ownership Across Bounded Contexts:**
> - **`Academic Service`:** Authoritatively owns `AcademicProgram`, `Semester`, `Course`, `Section`, `SectionLecturer`, `Classroom`, `SectionSchedule`, `GradeSheet`, `GradeComponent`, and `StudentGrade`.
> - **`Registration Service`:** Manages high-throughput `Enrollment` state transitions, in-memory atomic paired seat quotas (`THEORY` + `PRACTICE`), program cohort verification, and schedule planner drafts.
> - **`Auth Service`:** Authoritatively owns `UserAccount`, credential hashing, and security role mappings.

---

## 1.2. State Machine Diagrams

### 1.2.1. Grade Sheet Lifecycle State Machine

```mermaid
stateDiagram-v2
    [*] --> Draft : Lecturer begins semester grade entry
    
    Draft --> Draft : Update component scores (0.0 - 10.0)
    Draft --> Submitted : Lecturer submits complete sheet (Weights = 100%)
    
    state Submitted {
        [*] --> InReview
        InReview --> RequiresCorrection : Academic Affairs flags inconsistency
        RequiresCorrection --> InReview : Lecturer resubmits corrections
    }

    Submitted --> Draft : Sheet rejected with feedback
    Submitted --> Finalized : Academic Affairs approves & publishes
    
    state Finalized {
        [*] --> PublishedToStudents
        PublishedToStudents --> RectificationPending : Formal Grade Appeal Approved
        RectificationPending --> PublishedToStudents : Rectification audited & committed
    }

    Finalized --> [*] : Term grades locked into official transcript
```

### 1.2.2. Student Administrative Request State Machine

```mermaid
stateDiagram-v2
    [*] --> Submitted : Student files document request online
    
    Submitted --> InReview : Assigned staff opens ticket
    Submitted --> Cancelled : Student withdraws request
    
    InReview --> RequiresInfo : Staff requests supplementary documents
    RequiresInfo --> InReview : Student uploads missing files
    
    InReview --> Rejected : Request fails policy criteria (with reason)
    InReview --> Approved : Staff approves certificate generation
    
    Approved --> ReadyForPickup : Physical/Digital document prepared
    ReadyForPickup --> Completed : Student collects document
    
    Completed --> [*]
    Rejected --> [*]
    Cancelled --> [*]
```

### 1.2.3. Grade Appeal & Score Rectification State Machine (`FR-20`, `FR-24`, `BR-13`, `BR-17`)

While a section grade sheet remains immutable once transitioned to `FINALIZED` (`BR-13`), individual students may lodge formal grade review requests (`Phúc khảo` under `FR-24`) strictly within the appeal window configured and opened by Academic Affairs staff (`BR-17`). The state machine below specifies the exception lifecycle governing individual grade appeals and audit-logged grade rectifications:

```mermaid
stateDiagram-v2
    [*] --> AppealSubmitted : Student files grade appeal online within active appeal window
    
    AppealSubmitted --> Rejected_WindowClosed : Filed after appeal deadline set by Academic Affairs (Rejected)
    AppealSubmitted --> UnderInitialReview : Academic & Administrative Staff validates petition completeness
    
    UnderInitialReview --> ForwardedToExaminer : Staff assigns exam paper to Department / Re-evaluation Committee
    
    state InReEvaluation {
        ForwardedToExaminer --> PaperReAssessed : Designated faculty regrades examination paper
        PaperReAssessed --> ScoreUnchanged : Re-evaluated score confirms original grade
        PaperReAssessed --> ScoreRevised : Re-evaluated score differs (Justification dossier compiled)
    }
    
    ScoreUnchanged --> AppealClosed_Maintained : Staff dispatches notification to student (Score retained)
    
    ScoreRevised --> PendingStaffApproval : Lecturer submits rectification proposal with evidence dossier
    PendingStaffApproval --> RectificationApproved : Academic & Administrative Staff approves official amendment
    PendingStaffApproval --> RectificationRejected : Staff rejects amendment due to procedural deficiency
    
    state RectificationApproved {
        [*] --> AppendAuditLog : Append immutable entry into Grade_Correction_Log (Old score, New score, Reason, Approver ID)
        AppendAuditLog --> RecalculateAcademicStanding : System recalculates Semester GPA, Cumulative GPA, and Completed Credits
        RecalculateAcademicStanding --> UpdateOfficialTranscript : Revised grade committed to student's official grade report
    }
    
    RectificationApproved --> AppealCompleted : Student notified & updated grade published
    AppealClosed_Maintained --> [*]
    AppealCompleted --> [*]
    Rejected_WindowClosed --> [*]
    RectificationRejected --> AppealClosed_Maintained
```

> [!NOTE]
> **Separation of Duties & Invariant Guarantees (`DR-GRD-04`, `DR-GRD-05`):**
> 1. Neither the original instructor nor the re-evaluating examiner can directly overwrite finalized grades in the database.
> 2. All score mutations require explicit secondary authorization from Academic & Administrative Staff (`ADM`).
> 3. Every approved correction automatically appends to the immutable audit trail (`Grade_Correction_Log`) recording timestamp, prior score, revised score, instructor justification, and approving officer ID.

---

## 1.3. Key Sequence Diagrams

### 1.3.1. High-Concurrency Section Enrollment Flow (Registration Service)

The sequence diagram illustrates how the decoupled **Course Registration Service** handles registration flash crowds without database server starvation, utilizing an in-memory Redis Lua atomic quota decrement (supporting paired Theory + Practice seats) followed by asynchronous write-behind database persistence:

```mermaid
sequenceDiagram
    autonumber
    actor Student
    participant Browser as Svelte Frontend
    participant Gateway as Nginx API Gateway
    participant RegSvc as Registration Service
    participant Redis as Redis (Atomic Lua Script)
    participant Queue as Message Queue (Redis Streams)
    participant Worker as Persistence Worker
    participant DB as PostgreSQL (Registration DB)

    Student->>Browser: Select Section "CSC10002_01" (Theory + Practice)
    Browser->>Gateway: POST /api/registration/sections/register (section_id, Bearer JWT)
    Gateway->>RegSvc: Forward request with X-Request-ID (Rate Limit <= 3 req/s)
    
    RegSvc->>Redis: EVALSHA seat_reserve.lua (section_key, student_key, course_id, max_credits)
    alt Section Full (seats <= 0)
        Redis-->>RegSvc: Return 0 (SECTION_FULL)
        RegSvc-->>Gateway: HTTP 409 Conflict {"code": "SECTION_FULL"} (Latency < 2ms, 0 DB locks)
        Gateway-->>Browser: Render "Selected Section capacity reached" error toast
    else Program Cohort Mismatch or Duplicate Course
        Redis-->>RegSvc: Return -1 (POLICY_VIOLATION)
        RegSvc-->>Gateway: HTTP 403 Forbidden {"code": "PROGRAM_COHORT_MISMATCH"}
        Gateway-->>Browser: Render warning notification ("Course track not eligible for student cohort")
    else Seats Available & All Policies Satisfied
        Redis-->>RegSvc: Return 1 (Section seat quota atomically decremented)
        RegSvc->>Queue: XADD enrollment_stream (student_id, section_id, timestamp)
        RegSvc-->>Gateway: HTTP 200 OK {"status": "CONFIRMED", "message": "Successfully enrolled"} (Latency < 10ms)
        Gateway-->>Browser: JSON Payload
        Browser-->>Student: Update Timetable grid & display success notification (both Theory & Practice scheduled)

        critical Asynchronous Write-Behind DB Persistence
            Worker->>Queue: XREADGROUP enrollment_stream (Batch size: 50)
            Worker->>DB: INSERT INTO registration.enrollments (student_id, section_id, status) VALUES (?, ?, 'ACTIVE')
            Worker->>DB: UPDATE academic.sections SET current_enrolled = current_enrolled + 1 WHERE id = ?
            Worker->>Queue: XACK enrollment_stream
        end
    end
```

---

## 1.4. Class & Interface Specifications (Go & Svelte Interfaces)

### Backend Domain Interface (Go Idiomatic Structure)

```go
package domain

import (
	"context"
	"time"
	"github.com/google/uuid"
)

// Account models the core user identity pre-provisioned by university administration.
type Account struct {
	ID         uuid.UUID `json:"id"`
	Identifier string    `json:"identifier"` // MSSV or MSCB
	Email      string    `json:"email"`      // Institutional email
	Role       string    `json:"role"`       // "STUDENT" | "LECTURER" | "STAFF" | "ADMIN"
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}

// PasswordCredential stores cryptographic password hash for local credential logins.
type PasswordCredential struct {
	AccountID      uuid.UUID `json:"account_id"`
	PasswordHash   string    `json:"-"`
	UpdatedAt      time.Time `json:"updated_at"`
	FailedAttempts int       `json:"failed_attempts"`
}

// OAuthIdentity links external institutional Single Sign-On (e.g. Google OIDC) to an Account.
type OAuthIdentity struct {
	ID             uuid.UUID `json:"id"`
	AccountID      uuid.UUID `json:"account_id"`
	Provider       string    `json:"provider"`         // "GOOGLE" | "VNU_SSO"
	ProviderUserID string    `json:"provider_user_id"` // Google sub claim
	ProviderEmail  string    `json:"provider_email"`
	LinkedAt       time.Time `json:"linked_at"`
}

// AcademicProgram models Standard (Đại trà) vs Project-Based (Đề án / CLC / APCS / VP) tracks.
type AcademicProgram struct {
	ID                     uuid.UUID `json:"id"`
	ProgramCode            string    `json:"program_code"` // e.g. "CNTT_CHUAN", "KHMT_APCS"
	ProgramName            string    `json:"program_name"`
	ProgramType            string    `json:"program_type"` // "STANDARD" | "PROJECT_BASED"
	TotalSemestersPerYear  int       `json:"total_semesters_per_year"` // 2 (Standard) vs 3 (Project-Based)
	ManagingUnit           string    `json:"managing_unit"` // "PHONG_DAO_TAO" | "VP_DE_AN"
}

// Semester models academic term cycles per program type (Trimester support for Project-Based).
type Semester struct {
	ID           uuid.UUID `json:"id"`
	AcademicYear string    `json:"academic_year"` // e.g. "2026-2027"
	TermNumber   int       `json:"term_number"`   // 1, 2, or 3
	ProgramType  string    `json:"program_type"`  // "STANDARD" | "PROJECT_BASED"
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	Status       string    `json:"status"`        // "UPCOMING" | "ACTIVE" | "COMPLETED"
}

// Classroom models physical facility inventory across campus locations (CS1 vs CS2).
type Classroom struct {
	ID           uuid.UUID `json:"id"`
	RoomCode     string    `json:"room_code"`     // e.g. "C32", "Lab_I41"
	Building     string    `json:"building"`      // e.g. "Tòa C", "Tòa I"
	Campus       string    `json:"campus"`        // "CS1_NV_CU" | "CS2_LINH_TRUNG"
	RoomCapacity int       `json:"room_capacity"`
	RoomType     string    `json:"room_type"`     // "THEORY" | "COMPUTER_LAB" | "HALL"
}

// Section models a course offering (lớp học phần) encapsulating Theory and integrated Practice sessions.
type Section struct {
	ID                       uuid.UUID `json:"id"`
	CourseID                 uuid.UUID `json:"course_id"`
	SemesterID               uuid.UUID `json:"semester_id"`
	SectionCode              string    `json:"section_code"` // e.g. "CSC10002_01"
	MaxCapacity              int       `json:"max_capacity"`
	CurrentEnrolled          int       `json:"current_enrolled"`
	TargetProgramType        string    `json:"target_program_type"` // "STANDARD" | "PROJECT_BASED"
	IsCrossEnrollmentAllowed bool      `json:"is_cross_enrollment_allowed"`
}

// SectionLecturer models N:M co-teaching & TA relationships on sections.
type SectionLecturer struct {
	SectionID  uuid.UUID `json:"section_id"`
	LecturerID uuid.UUID `json:"lecturer_id"`
	Role       string    `json:"role"`        // "PRIMARY" | "CO_LECTURER" | "TA"
	IsPrimary  bool      `json:"is_primary"`
	AssignedAt time.Time `json:"assigned_at"`
}

// GradeComponent represents a configurable scoring item within a section's assessment rubric.
type GradeComponent struct {
	ID               uuid.UUID `json:"id"`
	GradeSheetID     uuid.UUID `json:"grade_sheet_id"`
	ComponentName    string    `json:"component_name"`
	WeightPercentage float64   `json:"weight_percentage"`
	MaxScore         float64   `json:"max_score"`
	Description      string    `json:"description"`
	DisplayOrder     int       `json:"display_order"`
}

// StudentGrade represents an evaluated score entry for a student's enrollment on a component.
type StudentGrade struct {
	ID               uuid.UUID  `json:"id"`
	GradeComponentID uuid.UUID  `json:"grade_component_id"`
	EnrollmentID     uuid.UUID  `json:"enrollment_id"`
	Score            *float64   `json:"score"`
	Notes            string     `json:"notes"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// RegistrationService defines domain contracts for high-concurrency course enrollment.
type RegistrationService interface {
	RegisterSection(ctx context.Context, studentID uuid.UUID, theorySectionID uuid.UUID, labSectionID *uuid.UUID) (*EnrollmentConfirmation, error)
	DropSection(ctx context.Context, studentID uuid.UUID, enrollmentID uuid.UUID) error
	GetPlannerSchedule(ctx context.Context, studentID uuid.UUID) (*ScheduleDraft, error)
	ValidateProgramEligibility(ctx context.Context, studentID uuid.UUID, sectionID uuid.UUID) (bool, error)
}

// RedisSeatAllocator defines atomic in-memory seat reservation using Lua scripts.
type RedisSeatAllocator interface {
	ReserveDualSeatAtomic(ctx context.Context, theorySectionID uuid.UUID, labSectionID *uuid.UUID, studentID uuid.UUID, courseID string, maxCredits int) (int, error)
	ReleaseDualSeatAtomic(ctx context.Context, theorySectionID uuid.UUID, labSectionID *uuid.UUID, studentID uuid.UUID, courseID string) error
	PrewarmSectionQuota(ctx context.Context, sectionID uuid.UUID, capacity int) error
}

// EnrollmentQueuePublisher defines the asynchronous buffer contract for persistence.
type EnrollmentQueuePublisher interface {
	EnqueueEnrollment(ctx context.Context, event EnrollmentEvent) error
}

// EnrollmentRepository defines transactional persistence contracts for confirmed enrollments.
type EnrollmentRepository interface {
	BatchInsertEnrollments(ctx context.Context, enrollments []Enrollment) error
	FindActiveByStudentID(ctx context.Context, studentID uuid.UUID) ([]Enrollment, error)
	UpdateStatus(ctx context.Context, enrollmentID uuid.UUID, status string) error
}

// GradebookService defines dynamic rubric management and the Four-Eyes grade approval lifecycle.
type GradebookService interface {
	ConfigureComponents(ctx context.Context, sheetID uuid.UUID, components []GradeComponent) error
	BatchUpdateScores(ctx context.Context, lecturerID uuid.UUID, scores []StudentGrade) error
	SubmitGradeSheet(ctx context.Context, lecturerID uuid.UUID, sheetID uuid.UUID) error
	ApproveAndFinalize(ctx context.Context, officerID uuid.UUID, sheetID uuid.UUID) error
	CalculateOverallScores(ctx context.Context, sheetID uuid.UUID) (map[uuid.UUID]float64, error)
	AuditGradeRectification(ctx context.Context, req GradeCorrectionRequest) error
}
```

---

## 1.5. Principles and Design Patterns Justified

1. **Single Responsibility Principle (SRP) & Bounded Contexts:**
   - Each microservice owns one coherent operational domain: `auth-service` (`8081`) manages identities; `academic-service` (`8082`) manages catalog schemas and schedules; `registration-service` (`8083`) manages high-throughput course enrollment; `grades-service` (`8084`) manages dynamic rubrics, Four-Eyes gradebook, and GPA; `affairs-service` (`8085`) manages administrative student requests, simulated tuition, announcements, and notification inbox; `notification-worker` processes async Redis Streams events.
2. **Repository & Dependency Inversion Pattern (DIP):**
   - Domain business logic in Golang depends on abstract interfaces (`EnrollmentRepository`, `RedisSeatAllocator`), allowing fast in-memory mocking during unit tests and decoupling persistence engines from business invariants.
3. **In-Memory Atomic Allocation & Write-Behind Asynchronous Queue Pattern:**
   - Instead of subjecting relational databases to severe lock contention (`SELECT FOR UPDATE`), the Registration Service executes atomic Lua scripts on Redis for sub-2ms seat quota reservations. Successful reservations are pushed to Redis Streams and committed to PostgreSQL by asynchronous workers, providing linear scalability and 100% race-condition protection.
4. **Observer / Asynchronous Event Dispatch Pattern:**
   - Non-critical side effects (in-app notifications, transactional email alerts, schedule pre-warming) are emitted as domain events and processed asynchronously by background consumers without blocking transactional HTTP responses.

---


---

## 1.6. Additional Service Sequence Diagrams

### 1.6.1. Grade submission and finalization

```mermaid
sequenceDiagram
    actor Lecturer
    actor Staff as Authorized Academic Affairs
    participant FE as Frontend
    participant GW as Gateway
    participant Academic as Academic Service
    participant DB as Academic DB
    participant Notif as Notification Service

    Lecturer->>FE: Enter scores for assigned section
    FE->>GW: Save draft / submit grade sheet
    GW->>Academic: Forward request
    Academic->>Academic: Check section assignment and component permission
    Academic->>DB: Save draft or submitted sheet
    Academic-->>FE: Submission status

    Staff->>FE: Review grade sheet
    FE->>Academic: Approve / return for correction
    Academic->>Academic: Check reviewer permission
    Academic->>DB: Update workflow state and audit record
    Academic-->>FE: Decision recorded
    Academic-->>Notif: Request notification
    Notif-->>Lecturer: In-app/email status notification
```

The notification is asynchronous and does not determine whether the grade decision was committed.

### 1.6.2. Student document request

```mermaid
sequenceDiagram
    actor Student
    actor Staff as Academic Affairs
    participant FE as Frontend
    participant GW as Gateway
    participant Affairs as Student Affairs Service
    participant DB as Student Affairs DB
    participant Notif as Notification Service

    Student->>FE: Submit document request
    FE->>GW: POST request
    GW->>Affairs: Forward request
    Affairs->>DB: Save request and status history
    Affairs-->>FE: Request submitted

    Staff->>FE: Review request
    FE->>Affairs: Approve / reject / request more information
    Affairs->>DB: Save decision and audit history
    Affairs-->>Notif: Request status notification
    Notif-->>Student: In-app notification
```

---


---

# 2. Data Design (Weight: 20%)

## 2.1. Relational Entity-Relationship Diagram (ERD)

```mermaid
erDiagram
    ACCOUNTS ||--o| PASSWORDS : has
    ACCOUNTS ||--o{ OAUTH_IDENTITIES : links
    ACCOUNTS ||--o| STUDENTS : identifies
    ACCOUNTS ||--o| LECTURERS : identifies
    
    ACADEMIC_PROGRAMS ||--o{ STUDENTS : categorizes
    ACADEMIC_PROGRAMS ||--o{ SEMESTERS : plans
    SEMESTERS ||--o{ SECTIONS : offers_in
    COURSES ||--o{ SECTIONS : defines
    
    SECTIONS ||--o{ SECTION_LECTURERS : assigns
    LECTURERS ||--o{ SECTION_LECTURERS : teaches
    
    SECTIONS ||--o{ SECTION_SCHEDULES : timetables
    CLASSROOMS ||--o{ SECTION_SCHEDULES : accommodates
    
    STUDENTS ||--o{ ENROLLMENTS : registers
    SECTIONS ||--o{ ENROLLMENTS : enrolls
    
    SECTIONS ||--|| GRADE_SHEETS : evaluates
    GRADE_SHEETS ||--o{ GRADE_COMPONENTS : defines
    GRADE_COMPONENTS ||--o{ STUDENT_GRADES : scores
    ENROLLMENTS ||--o{ STUDENT_GRADES : evaluates
    
    STUDENTS ||--o{ STUDENT_REQUESTS : submits
    STUDENT_REQUESTS ||--o{ REQUEST_AUDIT_LOGS : tracks

    ACADEMIC_PROGRAMS {
        uuid id PK
        varchar program_code UK
        varchar program_name
        varchar program_type
        smallint total_semesters_per_year
        varchar managing_unit
    }

    SEMESTERS {
        uuid id PK
        varchar academic_year
        smallint term_number
        varchar program_type
        date start_date
        date end_date
        varchar status
    }

    CLASSROOMS {
        uuid id PK
        varchar room_code UK
        varchar building
        varchar campus
        integer room_capacity
        varchar room_type
    }

    ACCOUNTS {
        uuid id PK
        varchar identifier UK
        varchar email UK
        varchar role
        boolean is_active
        timestamp created_at
    }

    PASSWORDS {
        uuid account_id PK, FK
        varchar password_hash
        timestamp updated_at
        integer failed_attempts
    }

    OAUTH_IDENTITIES {
        uuid id PK
        uuid account_id FK
        varchar provider
        varchar provider_user_id UK
        varchar provider_email
        timestamp linked_at
    }

    STUDENTS {
        uuid id PK, FK
        varchar mssv UK
        varchar full_name
        uuid program_id FK
        integer cohort_year
        numeric cumulative_gpa
        integer completed_credits
    }

    LECTURERS {
        uuid id PK, FK
        varchar staff_code UK
        varchar full_name
        varchar department
    }

    COURSES {
        uuid id PK
        varchar course_code UK
        varchar course_name
        integer credits
        boolean has_lab
    }

    SECTIONS {
        uuid id PK
        uuid course_id FK
        uuid semester_id FK
        varchar section_code
        integer max_capacity
        integer current_enrolled
        varchar target_program_type
        boolean is_cross_enrollment_allowed
    }

    SECTION_LECTURERS {
        uuid section_id PK, FK
        uuid lecturer_id PK, FK
        varchar role
        boolean is_primary
        timestamp assigned_at
    }

    SECTION_SCHEDULES {
        uuid id PK
        uuid section_id FK
        uuid classroom_id FK
        varchar session_type
        smallint day_of_week
        smallint start_period
        smallint end_period
    }

    ENROLLMENTS {
        uuid id PK
        uuid student_id FK
        uuid section_id FK
        varchar status
        timestamp registered_at
    }

    GRADE_SHEETS {
        uuid id PK
        uuid section_id FK, UK
        varchar status
        timestamp submitted_at
        timestamp finalized_at
    }

    GRADE_COMPONENTS {
        uuid id PK
        uuid grade_sheet_id FK
        varchar component_name
        numeric weight_percentage
        numeric max_score
        text description
        smallint display_order
    }

    STUDENT_GRADES {
        uuid id PK
        uuid grade_component_id FK
        uuid enrollment_id FK
        numeric score
        text notes
        timestamp updated_at
    }
```

---

## 2.2. Detailed Table Specifications & Integrity Constraints (`T02-PA3.pdf` §5.2 — 46 Physical Tables)

> **Shared Audit Columns:** All 46 physical tables in PostgreSQL 16 include `created_at` and `updated_at` (`TIMESTAMPTZ, NOT NULL, DEFAULT CURRENT_TIMESTAMP`); `created_at` is immutable and `updated_at` is maintained by a `BEFORE UPDATE` trigger.

### Schema 1: `auth` (5 tables)

| Table | Columns & Types | Constraints (PK, FK, NOT NULL, UNIQUE, CHECK) | Description |
| :--- | :--- | :--- | :--- |
| **`auth.accounts`** | `id: UUID`; `identifier: VARCHAR(30)`; `email: VARCHAR(255)`; `full_name: VARCHAR(150)`; `is_active: BOOLEAN` | `id [PK, NN]`; `identifier [NN, UNIQUE]`; `email [NN, UNIQUE]` | Stable internal identity (`MSSV`/`MSCB`). |
| **`auth.passwords`** | `account_id: UUID`; `password_hash: VARCHAR(255)`; `failed_attempts: INTEGER` | `account_id [PK, FK -> auth.accounts(id), NN]`; `failed_attempts [NN, DEFAULT 0, CHECK >= 0]` | Optional local Argon2id/bcrypt credential. |
| **`auth.oauth_identities`** | `id: UUID`; `account_id: UUID`; `provider: VARCHAR(30)`; `provider_user_id: VARCHAR(255)` | `id [PK, NN]`; `account_id [FK -> auth.accounts(id), NN]`; `UNIQUE(provider, provider_user_id)` | External OAuth/SSO identity link. |
| **`auth.roles`** | `code: VARCHAR(30)`; `name: VARCHAR(100)` | `code [PK, NN]` | `STUDENT`, `LECTURER`, `ACADEMIC_STAFF`, `AFFAIRS_STAFF`, `SYSTEM_ADMIN`. |
| **`auth.account_roles`** | `account_id: UUID`; `role_code: VARCHAR(30)` | `PK(account_id, role_code)`; `account_id [FK -> auth.accounts(id), NN]`; `role_code [FK -> auth.roles(code), NN]` | Role assignments per account. |

> **Implemented Post-PA3 Addition (PR #22 / #33):** In the live Go/PostgreSQL backend migrations (`00039_personal_profiles.sql` and service-isolated `db/services/00038_personal_profiles.sql`), an additional owner-only table **`identity.personal_profiles`** (`user_id BIGINT PK REFERENCES identity.users(id) ON DELETE CASCADE`, `version INTEGER NOT NULL CHECK (version > 0)`, `details JSONB NOT NULL`) stores self-declared contact fields (`phone`, `personal_email`, `current_address`, `permanent_address`, `emergency_contact`, `ethnicity`, `religion`), `hidden` field list (max 7), `custom` fields (max 20), and an optional base64 JPEG/PNG `photo` ($\le$ 512 KiB, $\le$ 2048$\times$2048 px). It is never exposed in JWT claims, staff directories, or shared user projections.

### Schema 2: `academic` (23 tables — Catalog, Schedules, Grades & Exams)

| Table | Columns & Types | Constraints (PK, FK, NOT NULL, UNIQUE, CHECK) | Description |
| :--- | :--- | :--- | :--- |
| **`academic.faculties`** | `id: UUID`; `faculty_code: VARCHAR(20)`; `faculty_name: VARCHAR(100)` | `id [PK, NN]`; `faculty_code [NN, UNIQUE]` | Faculty identity. |
| **`academic.departments`** | `id: UUID`; `faculty_id: UUID`; `department_code: VARCHAR(20)`; `department_name: VARCHAR(100)` | `id [PK, NN]`; `faculty_id [FK -> academic.faculties(id), NN]`; `department_code [NN, UNIQUE]` | Department identity. |
| **`academic.program_types`** | `code: VARCHAR(20)`; `terms_per_year: SMALLINT`; `managing_unit: VARCHAR(30)` | `code [PK, NN, CHECK IN ('STANDARD', 'PROJECT_BASED')]`; `terms_per_year [NN, STANDARD=2, PROJECT_BASED=3]`; `managing_unit [NN, CHECK IN ('PHONG_DAO_TAO', 'VP_DE_AN')]` | Academic track policy. |
| **`academic.programs`** | `id: UUID`; `program_code: VARCHAR(20)`; `program_name: VARCHAR(100)`; `program_type: VARCHAR(20)`; `faculty_id: UUID` | `id [PK, NN]`; `program_code [NN, UNIQUE]`; `program_name [NN]`; `program_type [FK -> academic.program_types(code), NN]`; `faculty_id [FK -> academic.faculties(id), NN]` | Curriculum degree program. |
| **`academic.students`** | `id: UUID`; `program_id: UUID`; `cohort_year: SMALLINT`; `academic_status: VARCHAR(20)`; `advisor_id: UUID`; `contact_phone: VARCHAR(30)`; `contact_address: TEXT` | `id [PK, FK -> auth.accounts(id), NN]`; `program_id [FK -> academic.programs(id), NN]`; `cohort_year [NN, CHECK BETWEEN 2000 AND 2100]`; `academic_status [NN, DEFAULT 'ACTIVE', CHECK IN ('ACTIVE', 'SUSPENDED', 'GRADUATED', 'WITHDRAWN')]`; `advisor_id [FK -> academic.lecturers(id), NULL]` | Student profile (`FR-05`, `BR-19`). |
| **`academic.lecturers`** | `id: UUID`; `department_id: UUID` | `id [PK, FK -> auth.accounts(id), NN]`; `department_id [FK -> academic.departments(id), NN]` | Lecturer / TA profile. |
| **`academic.semesters`** | `id: UUID`; `academic_year: VARCHAR(9)`; `term_number: SMALLINT`; `program_type: VARCHAR(20)`; `start_date: DATE`; `end_date: DATE`; `status: VARCHAR(15)` | `id [PK, NN]`; `UNIQUE(academic_year, term_number, program_type)`; `term_number [NN, CHECK BETWEEN 1 AND 3]`; `program_type [FK -> academic.program_types(code), NN]`; `end_date [NN, CHECK > start_date]`; `status [NN, DEFAULT 'UPCOMING', CHECK IN ('UPCOMING', 'ACTIVE', 'COMPLETED')]` | Academic term cycle. |
| **`academic.courses`** | `id: UUID`; `course_code: VARCHAR(20)`; `course_name: VARCHAR(150)`; `department_id: UUID`; `credits: SMALLINT`; `has_lab: BOOLEAN` | `id [PK, NN]`; `course_code [NN, UNIQUE]`; `department_id [FK -> academic.departments(id), NN]`; `credits [NN, CHECK > 0]` | Root course identity. |
| **`academic.course_prerequisites`** | `course_id: UUID`; `prerequisite_course_id: UUID` | `PK(course_id, prerequisite_course_id)`; `FK -> academic.courses(id)`; `CHECK (prerequisite_course_id != course_id)` | Course prerequisites. |
| **`academic.classrooms`** | `id: UUID`; `room_code: VARCHAR(20)`; `building: VARCHAR(30)`; `campus: VARCHAR(20)`; `room_capacity: INTEGER`; `room_type: VARCHAR(20)` | `id [PK, NN]`; `UNIQUE(campus, building, room_code)`; `campus [NN, CHECK IN ('CS1_NV_CU', 'CS2_LINH_TRUNG')]`; `room_capacity [NN, CHECK > 0]`; `room_type [NN, CHECK IN ('THEORY', 'COMPUTER_LAB', 'HALL')]` | Physical room inventory. |
| **`academic.sections`** | `id: UUID`; `course_id: UUID`; `semester_id: UUID`; `section_code: VARCHAR(30)`; `max_capacity: INTEGER`; `is_cross_enrollment_allowed: BOOLEAN`; `status: VARCHAR(15)` | `id [PK, NN]`; `course_id [FK -> academic.courses(id), NN]`; `semester_id [FK -> academic.semesters(id), NN]`; `UNIQUE(semester_id, section_code)`; `max_capacity [NN, CHECK > 0]`; `status [NN, DEFAULT 'DRAFT', CHECK IN ('DRAFT', 'PUBLISHED', 'CLOSED')]` | Unified selectable section. |
| **`academic.section_lecturers`** | `section_id: UUID`; `lecturer_id: UUID`; `role: VARCHAR(20)` | `PK(section_id, lecturer_id)`; `section_id [FK -> academic.sections(id), NN]`; `lecturer_id [FK -> academic.lecturers(id), NN]`; `role [NN, CHECK IN ('PRIMARY', 'CO_LECTURER', 'TA')]` | Co-teaching & TA assignments. |
| **`academic.section_schedules`** | `id: UUID`; `section_id: UUID`; `classroom_id: UUID`; `session_type: VARCHAR(15)`; `day_of_week: SMALLINT`; `start_period: SMALLINT`; `end_period: SMALLINT` | `id [PK, NN]`; `section_id [FK -> academic.sections(id), NN]`; `classroom_id [FK -> academic.classrooms(id), NN]`; `session_type [NN, CHECK IN ('THEORY', 'PRACTICE')]`; `day_of_week [NN, CHECK BETWEEN 2 AND 8]`; `start_period [NN, CHECK BETWEEN 1 AND 12]`; `end_period [NN, CHECK BETWEEN start_period AND 12]` | Weekly Theory/Practice meetings. |
| **`academic.grade_sheets`** | `id: UUID`; `section_id: UUID`; `status: VARCHAR(15)`; `submitted_by: UUID`; `submitted_at: TIMESTAMPTZ`; `finalized_by: UUID`; `finalized_at: TIMESTAMPTZ`; `version: BIGINT` | `id [PK, NN]`; `section_id [FK -> academic.sections(id), NN, UNIQUE]`; `status [NN, DEFAULT 'DRAFT', CHECK IN ('DRAFT', 'SUBMITTED', 'FINALIZED')]`; `submitted_by [NULL, FK -> auth.accounts(id)]`; `finalized_by [NULL, FK -> auth.accounts(id)]`; `version [NN, DEFAULT 1, CHECK > 0]` | Section grade sheet (`SM-02`). |
| **`academic.grade_components`** | `id: UUID`; `grade_sheet_id: UUID`; `component_name: VARCHAR(50)`; `weight_percentage: NUMERIC(5,2)`; `display_order: SMALLINT`; `description: TEXT` | `id [PK, NN]`; `grade_sheet_id [FK -> academic.grade_sheets(id), NN]`; `UNIQUE(grade_sheet_id, component_name)`; `weight_percentage [NN, CHECK > 0 AND <= 100]`; `display_order [NN, CHECK > 0, UNIQUE(grade_sheet_id, display_order)]` | Dynamic rubric component. |
| **`academic.student_grades`** | `id: UUID`; `grade_component_id: UUID`; `enrollment_id: UUID`; `score: NUMERIC(3,1)`; `notes: TEXT`; `updated_by: UUID` | `id [PK, NN]`; `grade_component_id [FK -> academic.grade_components(id), NN]`; `enrollment_id [FK -> registration.enrollments(id), NN]`; `UNIQUE(grade_component_id, enrollment_id)`; `score [NULL, CHECK BETWEEN 0.0 AND 10.0]`; `updated_by [FK -> auth.accounts(id), NN]` | Component-score row (`BR-09`). |
| **`academic.appeal_windows`** | `id: UUID`; `semester_id: UUID`; `opens_at: TIMESTAMPTZ`; `closes_at: TIMESTAMPTZ`; `status: VARCHAR(10)` | `id [PK, NN]`; `semester_id [FK -> academic.semesters(id), NN]`; `closes_at [NN, CHECK > opens_at]`; `status [NN, CHECK IN ('OPEN', 'CLOSED')]` | Configured appeal period (`BR-17`). |
| **`academic.grade_correction_logs`** | `id: UUID`; `student_grade_id: UUID`; `appeal_id: UUID`; `old_score: NUMERIC(3,1)`; `new_score: NUMERIC(3,1)`; `reason: TEXT`; `requested_by: UUID`; `approved_by: UUID` | `id [PK, NN]`; `student_grade_id [FK -> academic.student_grades(id), NN]`; `appeal_id [NULL, FK -> affairs.grade_appeals(id)]`; `old_score [NN, CHECK 0.0..10.0]`; `new_score [NN, CHECK 0.0..10.0 AND != old_score]`; `reason [NN, non-empty]`; `requested_by / approved_by [FK -> auth.accounts(id), NN, approved_by != requested_by]` | Immutable approved score amendment (`BR-13`). |
| **`academic.audit_logs`** | `id: UUID`; `actor_id: UUID`; `entity_type: VARCHAR(40)`; `entity_id: UUID`; `action: VARCHAR(50)`; `details: JSONB` | `id [PK, NN]`; `actor_id [FK -> auth.accounts(id), NN]` | Append-only academic audit record. |
| **`academic.exam_schedules`** | `id: UUID`; `section_id: UUID`; `classroom_id: UUID`; `exam_type: VARCHAR(15)`; `exam_date: DATE`; `start_time: TIME`; `duration_minutes: SMALLINT`; `status: VARCHAR(15)`; `notes: TEXT` | `id [PK, NN]`; `section_id [FK -> academic.sections(id), NN]`; `classroom_id [FK -> academic.classrooms(id), NN]`; `exam_type [NN, CHECK IN ('MIDTERM', 'FINAL', 'PRACTICE')]`; `duration_minutes [NN, CHECK > 0]`; `status [NN, DEFAULT 'DRAFT', CHECK IN ('DRAFT', 'PUBLISHED')]` | Exam sitting schedule. |
| **`academic.exam_proctors`** | `exam_schedule_id: UUID`; `lecturer_id: UUID`; `role: VARCHAR(20)` | `PK(exam_schedule_id, lecturer_id)`; `FK -> academic.exam_schedules(id)`; `FK -> academic.lecturers(id)`; `role [NN, CHECK IN ('CHIEF_PROCTOR', 'ASSISTANT_PROCTOR', 'SUPERVISOR')]` | Exam proctor assignment. |
| **`academic.student_exams`** | `id: UUID`; `exam_schedule_id: UUID`; `student_id: UUID`; `attendance_status: VARCHAR(15)` | `id [PK, NN]`; `UNIQUE(exam_schedule_id, student_id)`; `exam_schedule_id [FK -> academic.exam_schedules(id), NN]`; `student_id [FK -> academic.students(id), NN]`; `attendance_status [NN, DEFAULT 'SCHEDULED', CHECK IN ('SCHEDULED', 'PRESENT', 'ABSENT', 'EXEMPT')]` | Candidate exam registration. |
| **`academic.outbox_events`** | `id: UUID`; `aggregate_type: VARCHAR(40)`; `aggregate_id: UUID`; `aggregate_version: BIGINT`; `event_type: VARCHAR(60)`; `payload: JSONB`; `published_at: TIMESTAMPTZ`; `attempts: INTEGER` | `id [PK, NN]`; `aggregate_version [NN, CHECK > 0]`; `attempts [NN, DEFAULT 0, CHECK >= 0]` | Transactional outbox for grade/academic events. |

### Schema 3: `registration` (6 tables)

| Table | Columns & Types | Constraints (PK, FK, NOT NULL, UNIQUE, CHECK) | Description |
| :--- | :--- | :--- | :--- |
| **`registration.registration_windows`** | `id: UUID`; `semester_id: UUID`; `cohort_year: SMALLINT`; `opens_at: TIMESTAMPTZ`; `closes_at: TIMESTAMPTZ`; `drop_deadline: TIMESTAMPTZ`; `status: VARCHAR(15)` | `id [PK, NN]`; `semester_id [FK -> academic.semesters(id), NN]`; `cohort_year [NN, CHECK 2000..2100]`; `closes_at [NN, CHECK > opens_at]`; `drop_deadline [NN, CHECK BETWEEN opens_at AND closes_at]`; `status [NN, CHECK IN ('SCHEDULED', 'OPEN', 'SUSPENDED', 'CLOSED')]` | Registration/drop window (`BR-01`). |
| **`registration.enrollments`** | `id: UUID`; `student_id: UUID`; `section_id: UUID`; `status: VARCHAR(15)`; `dropped_at: TIMESTAMPTZ`; `version: BIGINT` | `id [PK, NN]`; `UNIQUE(student_id, section_id)`; `student_id [FK -> academic.students(id), NN]`; `section_id [FK -> academic.sections(id), NN]`; `status [NN, CHECK IN ('ACTIVE', 'DROPPED')]`; `dropped_at [NULL, DROPPED requires timestamp, ACTIVE requires NULL]`; `version [NN, CHECK > 0]` | Stable enrollment row (`SM-01`). |
| **`registration.operations`** | `id: UUID`; `student_id: UUID`; `section_id: UUID`; `idempotency_key: VARCHAR(100)`; `action: VARCHAR(10)`; `sequence_no: BIGINT`; `status: VARCHAR(15)`; `error_code: VARCHAR(50)`; `accepted_at: TIMESTAMPTZ`; `settled_at: TIMESTAMPTZ` | `id [PK, NN]`; `UNIQUE(student_id, idempotency_key)`; `UNIQUE(student_id, section_id, sequence_no)`; `action [NN, CHECK IN ('ADD', 'DROP')]`; `sequence_no [NN, CHECK > 0]`; `status [NN, CHECK IN ('COMMITTED', 'REJECTED')]`; `settled_at [NN, CHECK >= accepted_at]` | Durable idempotent command receipt. |
| **`registration.planner_drafts`** | `id: UUID`; `student_id: UUID`; `semester_id: UUID`; `name: VARCHAR(100)` | `id [PK, NN]`; `student_id [FK -> academic.students(id), NN]`; `semester_id [FK -> academic.semesters(id), NN]` | Saved hypothetical timetable (`BR-05`). |
| **`registration.planner_items`** | `planner_id: UUID`; `section_id: UUID` | `PK(planner_id, section_id)`; `planner_id [FK -> registration.planner_drafts(id), NN]`; `section_id [FK -> academic.sections(id), NN]` | Sections inside a planner draft. |
| **`registration.outbox_events`** | `id: UUID`; `aggregate_type: VARCHAR(40)`; `aggregate_id: UUID`; `aggregate_version: BIGINT`; `event_type: VARCHAR(60)`; `payload: JSONB`; `published_at: TIMESTAMPTZ`; `attempts: INTEGER` | `id [PK, NN]`; `aggregate_version [NN, CHECK > 0]`; `attempts [NN, DEFAULT 0, CHECK >= 0]` | Transactional outbox for registration events. |

### Schema 4: `affairs` (12 tables — Requests, Appeals, Tuition & Notifications)

| Table | Columns & Types | Constraints (PK, FK, NOT NULL, UNIQUE, CHECK) | Description |
| :--- | :--- | :--- | :--- |
| **`affairs.grade_appeals`** | `id: UUID`; `student_id: UUID`; `student_grade_id: UUID`; `appeal_window_id: UUID`; `reason: TEXT`; `status: VARCHAR(20)` | `id [PK, NN]`; `student_id [FK -> academic.students(id), NN]`; `student_grade_id [FK -> academic.student_grades(id), NN]`; `appeal_window_id [FK -> academic.appeal_windows(id), NN]`; `reason [NN, non-empty]`; `status [NN, CHECK IN ('SUBMITTED', 'UNDER_REVIEW', 'APPROVED', 'REJECTED', 'COMPLETED')]` | Student grade-review petition (`FR-24`). |
| **`affairs.request_types`** | `code: VARCHAR(40)`; `name: VARCHAR(100)`; `required_evidence: JSONB`; `is_active: BOOLEAN` | `code [PK, NN]` | Supported request categories. |
| **`affairs.student_requests`** | `id: UUID`; `tracking_code: VARCHAR(30)`; `student_id: UUID`; `request_type_code: VARCHAR(40)`; `idempotency_key: VARCHAR(100)`; `status: VARCHAR(25)`; `version: BIGINT`; `artifact_object_key: TEXT` | `id [PK, NN]`; `tracking_code [NN, UNIQUE]`; `UNIQUE(student_id, idempotency_key)`; `student_id [FK -> academic.students(id), NN]`; `request_type_code [FK -> affairs.request_types(code), NN]`; `status [NN, DEFAULT 'SUBMITTED', CHECK IN ('SUBMITTED', 'UNDER_REVIEW', 'REQUIRES_INFORMATION', 'APPROVED', 'REJECTED', 'COMPLETED')]`; `version [NN, DEFAULT 1, CHECK > 0]`; `artifact_object_key [NULL, UNIQUE when non-null]` | Administrative request identity (`SM-03`). |
| **`affairs.request_revisions`** | `id: UUID`; `request_id: UUID`; `revision_number: INTEGER`; `purpose: TEXT`; `submitted_at: TIMESTAMPTZ` | `id [PK, NN]`; `request_id [FK -> affairs.student_requests(id), NN]`; `UNIQUE(request_id, revision_number)`; `revision_number [NN, CHECK > 0]`; `purpose [NN, non-empty]` | Immutable content snapshot. |
| **`affairs.request_attachments`** | `id: UUID`; `revision_id: UUID`; `object_key: TEXT`; `original_name: VARCHAR(255)`; `mime_type: VARCHAR(100)`; `size_bytes: BIGINT`; `uploaded_at: TIMESTAMPTZ` | `id [PK, NN]`; `revision_id [FK -> affairs.request_revisions(id), NN]`; `object_key [NN, UNIQUE]`; `size_bytes [NN, CHECK > 0]` | Uploaded evidence metadata. |
| **`affairs.request_history`** | `id: UUID`; `request_id: UUID`; `from_status: VARCHAR(25)`; `to_status: VARCHAR(25)`; `actor_id: UUID`; `reason: TEXT` | `id [PK, NN]`; `request_id [FK -> affairs.student_requests(id), NN]`; `to_status [NN, valid SM-03 state]`; `actor_id [FK -> auth.accounts(id), NN]` | Immutable state transition audit (`BR-15`). |
| **`affairs.tuition_invoices`** | `id: UUID`; `student_id: UUID`; `semester_id: UUID`; `due_date: DATE` | `id [PK, NN]`; `UNIQUE(student_id, semester_id)`; `student_id [FK -> academic.students(id), NN]`; `semester_id [FK -> academic.semesters(id), NN]` | Semester tuition ledger. |
| **`affairs.tuition_items`** | `id: UUID`; `invoice_id: UUID`; `section_id: UUID`; `description: VARCHAR(200)`; `amount: NUMERIC(14,0)` | `id [PK, NN]`; `invoice_id [FK -> affairs.tuition_invoices(id), NN]`; `section_id [NULL, FK -> academic.sections(id)]`; `amount [NN, CHECK != 0]` | Posted charge or adjustment. |
| **`affairs.payment_records`** | `id: UUID`; `invoice_id: UUID`; `amount: NUMERIC(14,0)`; `status: VARCHAR(10)`; `recorded_by: UUID`; `recorded_at: TIMESTAMPTZ`; `replaces_payment_id: UUID`; `voided_by: UUID`; `voided_at: TIMESTAMPTZ`; `void_reason: TEXT` | `id [PK, NN]`; `invoice_id [FK -> affairs.tuition_invoices(id), NN]`; `amount [NN, CHECK > 0]`; `status [NN, DEFAULT 'RECORDED', CHECK IN ('RECORDED', 'VOID')]`; `recorded_by [FK -> auth.accounts(id), NN]`; `replaces_payment_id [NULL, FK -> affairs.payment_records(id), UNIQUE, CHECK != id]`; `voided_by [NULL, FK -> auth.accounts(id)]` | Simulated ledger payment (`FR-27`). |
| **`affairs.announcements`** | `id: UUID`; `author_id: UUID`; `title: VARCHAR(200)`; `body_markdown: TEXT`; `audience_type: VARCHAR(10)`; `program_id: UUID`; `faculty_id: UUID`; `published_at: TIMESTAMPTZ` | `id [PK, NN]`; `author_id [FK -> auth.accounts(id), NN]`; `audience_type [NN, CHECK IN ('GLOBAL', 'PROGRAM', 'FACULTY')]`; `program_id [NULL, FK -> academic.programs(id)]`; `faculty_id [NULL, FK -> academic.faculties(id)]` | Targeted markdown announcement (`FR-29`). |
| **`affairs.outbox_events`** | `id: UUID`; `aggregate_type: VARCHAR(40)`; `aggregate_id: UUID`; `aggregate_version: BIGINT`; `event_type: VARCHAR(60)`; `payload: JSONB`; `published_at: TIMESTAMPTZ`; `attempts: INTEGER` | `id [PK, NN]`; `aggregate_version [NN, CHECK > 0]`; `attempts [NN, DEFAULT 0, CHECK >= 0]` | Transactional outbox for affairs events. |
| **`affairs.notifications`** | `id: UUID`; `account_id: UUID`; `event_id: UUID`; `title: VARCHAR(200)`; `message: TEXT`; `target_type: VARCHAR(40)`; `target_id: UUID`; `read_at: TIMESTAMPTZ` | `id [PK, NN]`; `account_id [FK -> auth.accounts(id), NN]`; `UNIQUE(event_id, account_id)`; `event_id [NN]` | In-app notification (`FR-28`). |

---

## 2.3. Database Normalization Analysis (1NF $\rightarrow$ 3NF $\rightarrow$ BCNF)

The data model has been formally normalized to eliminate update, insertion, and deletion anomalies while ensuring mathematical compliance with **Boyce-Codd Normal Form (BCNF)**:

1. **First Normal Form (1NF):**
   - All attribute values are strictly atomic. Repeating groups of timetable meetings are decoupled into `academic.section_schedules`.
   - Variable course evaluation rubrics are decoupled into discrete rows in `academic.grade_components`.
   - Co-teaching and TA faculty assignments are normalized into `academic.section_lecturers`, eliminating multivalued arrays.
2. **Second Normal Form (2NF):**
   - Every relation utilizes a surrogate primary key (`id UUID PK`) or a composite primary key where all non-prime attributes functionally depend on the entire candidate key:
     - In `academic.section_lecturers`: Key is $\{section\_id, lecturer\_id\}$; non-prime attributes $\{role, is\_primary, assigned\_at\}$ depend on the full composite key.
     - In `academic.grade_components`: Non-prime attributes depend on $\{id\}$ or $\{grade\_sheet\_id, component\_name\}$.
     - In `academic.student_grades`: Non-prime attributes depend on $\{id\}$ or $\{grade\_component\_id, enrollment\_id\}$.
3. **Third Normal Form (3NF) & Boyce-Codd Normal Form (BCNF):**
   - **Definition:** A relational schema $R$ is in BCNF if for every non-trivial functional dependency $X \rightarrow Y$ in $F^+$, $X$ is a **superkey** of $R$.
   - **Resolution of Program & Student Transitive Dependencies:**
     - If `program_type` were stored in `academic.students`, a transitive dependency would arise: $mssv \rightarrow program\_id$ and $program\_id \rightarrow program\_type$, violating 3NF/BCNF.
     - In this normalized schema, `program_type` is isolated in `academic.programs` ($K = \{id\}$ or $\{program\_code\}$). `students` stores only `program_id FK`. Every determinant is a superkey.
   - **Resolution of Physical Facility & Campus Dependencies:**
     - Storing `campus` or `room_capacity` directly in `sections` or `section_schedules` would create the dependency: $room\_code \rightarrow \{building, campus, room\_capacity\}$, where $room\_code$ is not a superkey of sections.
     - Decoupling into `academic.classrooms` ensures that for every FD in classrooms, the determinant $\{id\}$ or $\{room\_code\}$ is a superkey, eliminating room update anomalies.
   - **Resolution of Theory-Practice Hierarchy:**
     - The distinction between Theory and Lab sub-sections is represented via self-referencing $\{section\_type, parent\_section\_id\}$ on candidate key $\{id\}$ or $\{semester\_id, section\_code\}$. No extraneous non-key dependencies exist.
   - **Resolution of Assessment Dependencies:**
     - Overall scores are dynamically calculated via views/queries, removing $\{attendance, midterm, \dots\} \rightarrow overall\_score$.
   - **Result:** Every determinant across all operational tables is a candidate key / superkey, establishing **100% BCNF compliance**.
   - **Controlled Intentional Denormalization Justification (`T02-PA3` §5.3):**
     - **Redis seat counters:** Support $O(1)$ seat availability checks and atomic Lua reservations (`seat_reserve.lua`) without recurrent `COUNT(*)` database aggregation or `SELECT FOR UPDATE` row-lock contention.
     - **Outbox event payloads, request revisions, grade correction logs, and posted tuition line items:** Preserve immutable historical snapshots and asynchronous event context via append-only semantics.

---

## 2.4. Indexing & Optimization Strategy (`T02-PA3.pdf` §5.3)

```sql
-- Eligible published sections in a selected term
CREATE INDEX idx_sections_published_term_course
  ON academic.sections (semester_id, course_id) WHERE status = 'PUBLISHED';

-- Student's current timetable/registration list and section roster
CREATE INDEX idx_enrollments_student_active
  ON registration.enrollments (student_id, section_id) WHERE status = 'ACTIVE';
CREATE INDEX idx_enrollments_section_active
  ON registration.enrollments (section_id, student_id) WHERE status = 'ACTIVE';

-- Integrated section meetings and lecturer assignment lookup
CREATE INDEX idx_section_schedules_section
  ON academic.section_schedules (section_id, day_of_week, start_period);
CREATE INDEX idx_section_schedules_room_day
  ON academic.section_schedules (classroom_id, day_of_week, start_period);
CREATE INDEX idx_section_lecturers_lecturer
  ON academic.section_lecturers (lecturer_id, section_id);
CREATE UNIQUE INDEX uq_section_primary_lecturer
  ON academic.section_lecturers (section_id) WHERE role = 'PRIMARY';

-- Active registration-window selection by term/cohort
CREATE INDEX idx_registration_windows_scope
  ON registration.registration_windows (semester_id, cohort_year, opens_at) WHERE status = 'OPEN';

-- Grade report/score lookup by enrollment and submitted grade sheet queue
CREATE INDEX idx_student_grades_enrollment
  ON academic.student_grades (enrollment_id, grade_component_id);
CREATE INDEX idx_grade_sheets_submitted
  ON academic.grade_sheets (submitted_at, id) WHERE status = 'SUBMITTED';

-- Personal exam schedule and assigned invigilator timetable
CREATE INDEX idx_student_exams_student
  ON academic.student_exams (student_id, exam_schedule_id);
CREATE INDEX idx_exam_schedules_section_date
  ON academic.exam_schedules (section_id, exam_date, start_time) WHERE status = 'PUBLISHED';
CREATE INDEX idx_exam_schedules_room_date
  ON academic.exam_schedules (classroom_id, exam_date, start_time);
CREATE INDEX idx_exam_proctors_lecturer
  ON academic.exam_proctors (lecturer_id, exam_schedule_id);

-- Oldest-first staff request queue, owner tracking, and transition history
CREATE INDEX idx_requests_queue
  ON affairs.student_requests (request_type_code, created_at, id)
  WHERE status IN ('SUBMITTED', 'UNDER_REVIEW');
CREATE INDEX idx_requests_student_created
  ON affairs.student_requests (student_id, created_at DESC, id);
CREATE INDEX idx_request_history_request_time
  ON affairs.request_history (request_id, created_at, id);
CREATE INDEX idx_request_attachments_revision
  ON affairs.request_attachments (revision_id);

-- Itemized tuition and non-void simulated payment totals
CREATE INDEX idx_tuition_items_invoice
  ON affairs.tuition_items (invoice_id);
CREATE INDEX idx_payment_records_invoice_recorded
  ON affairs.payment_records (invoice_id) WHERE status = 'RECORDED';

-- Notification list and unread badge
CREATE INDEX idx_notifications_account_created
  ON affairs.notifications (account_id, created_at DESC, id);
CREATE INDEX idx_notifications_account_unread
  ON affairs.notifications (account_id) WHERE read_at IS NULL;

-- Pending outbox publication in each owning service
CREATE INDEX idx_academic_outbox_pending
  ON academic.outbox_events (created_at, id) WHERE published_at IS NULL;
CREATE INDEX idx_registration_outbox_pending
  ON registration.outbox_events (created_at, id) WHERE published_at IS NULL;
CREATE INDEX idx_affairs_outbox_pending
  ON affairs.outbox_events (created_at, id) WHERE published_at IS NULL;
```

---


---

## 2.5. Data Ownership by Microservice

Each microservice exercises authoritative ownership over its bounded domain data. Cross-service database mutations are strictly prohibited.

| Data Domain | Microservice Owner | Storage Technology & Schemas |
|---|---|---|
| Credentials, accounts, roles, OAuth identities | **Auth Service** (`8081`) | PostgreSQL (`auth` schema) |
| Programs, semesters, courses, sections, classrooms, schedules, section lecturers, student profiles, exam schedules | **Academic Service** (`8082`) | PostgreSQL (`academic` schema) |
| Registration windows, high-throughput enrollments, operation receipts, schedule planner drafts, in-memory seat quotas | **Registration Service** (`8083`) | Redis 7 (Lua counters & Streams) + PostgreSQL (`registration` schema) |
| Grade sheets, dynamic rubrics, component scores, rectification logs, appeal windows | **Grades Service** (`8084`) | PostgreSQL (`academic` schema — co-located with table-level privileges per `T02-PA3` §5.1) |
| Student requests, revisions, attachments, grade appeals, simulated tuition, announcements, notification inbox | **Affairs Service** (`8085`) | PostgreSQL (`affairs` schema) + `affairs_uploads` volume |
| Async write-behind enrollment persistence & in-app notification fan-out | **Background Worker** (`notification-worker`) | Redis Streams (`portal67:events`) $\rightarrow$ PostgreSQL |

The implementation may run one PostgreSQL server/container for local development, but should use separate logical databases or clearly separated schemas and credentials per service. Avoid a single shared set of tables that all services can freely mutate.

Cross-service references should use stable IDs. When a service needs data from another service, use an API call, a locally stored read model, or a small domain event—not direct cross-service SQL updates.

---

