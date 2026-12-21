package academics

import (
	"errors"
	"time"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/term"
)

type CourseKind string

const (
	KindCourse           CourseKind = "course"
	KindSpecializedTopic CourseKind = "specialized_topic"
)

// TeachingRole is a lecturer's assignment on a section (PA3
// academic.section_lecturers).
type TeachingRole string

const (
	TeachingPrimary    TeachingRole = "PRIMARY"
	TeachingCoLecturer TeachingRole = "CO_LECTURER"
	TeachingAssistant  TeachingRole = "TA"
)

func (r TeachingRole) valid() bool {
	return r == TeachingPrimary || r == TeachingCoLecturer || r == TeachingAssistant
}

const (
	StatusEnrolled  = "enrolled"
	StatusCancelled = "cancelled"
)

var (
	ErrSectionNotFound     = errors.New("section not found")
	ErrEnrollmentNotFound  = errors.New("enrollment not found")
	ErrNotStudent          = errors.New("only active students can register")
	ErrAlreadyEnrolled     = errors.New("already registered for this section")
	ErrCourseTaken         = errors.New("already registered for another section of this course in the same term")
	ErrSectionFull         = errors.New("section is full")
	ErrRegistrationNotOpen = errors.New("registration for this term has not opened yet")
	ErrRegistrationClosed  = errors.New("registration for this term has closed")
	ErrGradingClosed       = errors.New("grading for this term has closed; grades are final")
	ErrAlreadyCancelled    = errors.New("enrollment is already cancelled")
	ErrAlreadyGraded       = errors.New("cannot cancel an enrollment that has a grade")
	ErrNotAssigned         = errors.New("you do not teach this section")
)

// WarningConflictDetected flags a registration whose schedules overlap the
// student's timetable. Overlaps are advisory and never block registration
// (BR-03, ADR-004).
const WarningConflictDetected = "CONFLICT_DETECTED"

// GradeInputError reports a grade entry that cannot be saved.
type GradeInputError struct {
	Message string
}

func (e *GradeInputError) Error() string { return e.Message }

// AssignmentError reports a teaching assignment that cannot be saved.
type AssignmentError struct {
	Message string
}

func (e *AssignmentError) Error() string { return e.Message }

var weekdayNames = map[int16]string{1: "Mon", 2: "Tue", 3: "Wed", 4: "Thu", 5: "Fri", 6: "Sat", 7: "Sun"}

// Term is a term with its registration and grading deadlines.
type Term struct {
	term.Term
	RegistrationOpensAt  time.Time `json:"registration_opens_at"`
	RegistrationClosesAt time.Time `json:"registration_closes_at"`
	GradingClosesAt      time.Time `json:"grading_closes_at"`
}

type Course struct {
	ID      int64      `json:"id,string"`
	Code    string     `json:"code"`
	Name    string     `json:"name"`
	Credits int16      `json:"credits"`
	Kind    CourseKind `json:"kind"`
}

type Lecturer struct {
	ID       int64  `json:"id,string"`
	FullName string `json:"full_name"`
}

// Schedule is one weekly session of a section (PA3 section_schedules): a day
// from 2 (Monday) to 8 (Sunday) and a range of the twelve daily periods.
type Schedule struct {
	ID          int64       `json:"id,string"`
	SessionType SessionType `json:"session_type"`
	DayOfWeek   int16       `json:"day_of_week"`
	StartPeriod int16       `json:"start_period"`
	EndPeriod   int16       `json:"end_period"`
	Classroom   Classroom   `json:"classroom"`
}

// SessionType tells a theory lecture from a practice (lab) session.
type SessionType string

const (
	SessionTheory   SessionType = "THEORY"
	SessionPractice SessionType = "PRACTICE"
)

// Classroom is the room of a schedule (PA3 classrooms).
type Classroom struct {
	ID       int64  `json:"id,string"`
	RoomCode string `json:"room_code"`
	Building string `json:"building"`
	Campus   string `json:"campus"`
}

type Section struct {
	PublicationStatus      string     `json:"publication_status"`
	DepartmentID           *int64     `json:"department_id,string,omitempty"`
	CohortYear             *int16     `json:"cohort_year,omitempty"`
	ID                     int64      `json:"id,string"`
	PublicID               *string    `json:"public_id,omitempty"`
	Term                   Term       `json:"term"`
	Course                 Course     `json:"course"`
	SectionCode            string     `json:"section_code"`
	Lecturer               Lecturer   `json:"lecturer"`
	Capacity               int32      `json:"capacity"`
	EnrolledCount          int32      `json:"enrolled_count"`
	SeatsAvailable         int32      `json:"seats_available"`
	Schedules              []Schedule `json:"schedules"`
	ProgramTrack           string     `json:"program_track"`
	CrossEnrollmentAllowed bool       `json:"is_cross_enrollment_allowed"`
	HasLab                 bool       `json:"has_lab"`
	// EnrollmentID is set when the current student has an active enrollment.
	EnrollmentID *int64 `json:"enrollment_id,string,omitempty"`
	// TeachingRole is set in a lecturer's own section list.
	TeachingRole *TeachingRole `json:"teaching_role,omitempty"`
}

type SectionFilter struct {
	IncludeUnpublished bool
	DepartmentID       *int64
	CohortYear         *int64
	Campus             string
	TermID             *int64
	Kind               *CourseKind
	Query              string
}

type Enrollment struct {
	ID              int64      `json:"id,string"`
	PublicID        *string    `json:"public_id,omitempty"`
	Status          string     `json:"status"`
	RegisteredAt    time.Time  `json:"registered_at"`
	CancelledAt     *time.Time `json:"cancelled_at"`
	SectionID       int64      `json:"section_id,string"`
	SectionPublicID *string    `json:"section_public_id,omitempty"`
	SectionCode     string     `json:"section_code"`
	Term            Term       `json:"term"`
	Course          Course     `json:"course"`
	LecturerName    string     `json:"lecturer_name"`
	Graded          bool       `json:"graded"`
}

// TimetableEntry is a schedule of one of the student's active enrollments.
// ConflictsWith holds the IDs of other entries that overlap it.
type TimetableEntry struct {
	Schedule
	EnrollmentID  int64    `json:"enrollment_id,string"`
	SectionID     int64    `json:"section_id,string"`
	SectionCode   string   `json:"section_code"`
	Term          Term     `json:"term"`
	CourseCode    string   `json:"course_code"`
	CourseName    string   `json:"course_name"`
	LecturerName  string   `json:"lecturer_name"`
	ConflictsWith []string `json:"conflicts_with"`
}

type ExamEntry struct {
	ID            int64     `json:"id,string"`
	Label         string    `json:"label"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	Room          *string   `json:"room"`
	SectionID     int64     `json:"section_id,string"`
	SectionCode   string    `json:"section_code"`
	Term          Term      `json:"term"`
	CourseCode    string    `json:"course_code"`
	CourseName    string    `json:"course_name"`
	ConflictsWith []string  `json:"conflicts_with"`
}

// Conflict describes an existing schedule that overlaps a registration.
type Conflict struct {
	CourseCode  string `json:"course_code"`
	SectionCode string `json:"section_code"`
	DayOfWeek   int16  `json:"day_of_week"`
	StartPeriod int16  `json:"start_period"`
	EndPeriod   int16  `json:"end_period"`
	RoomCode    string `json:"room_code"`
}

// CourseResult is one active enrollment with its grade, if any.
type CourseResult struct {
	SectionID         int64      `json:"section_id,string"`
	PublicationStatus string     `json:"publication_status"`
	FinalizedAt       *time.Time `json:"finalized_at"`
	ConversionMissing bool       `json:"conversion_missing,omitempty"`
	EnrollmentID      int64      `json:"enrollment_id,string"`
	Term              Term       `json:"-"`
	Course            Course     `json:"course"`
	SectionCode       string     `json:"section_code"`
	Score             *float64   `json:"score"`
	LetterGrade       *string    `json:"letter_grade"`
	GradePoints       *float64   `json:"grade_points"`
}

type TermResults struct {
	ConversionMissing bool           `json:"conversion_missing,omitempty"`
	Term              Term           `json:"term"`
	Courses           []CourseResult `json:"courses"`
	EarnedCredits     int            `json:"earned_credits"`
	GradedCredits     int            `json:"graded_credits"`
	GPA               *float64       `json:"gpa"`
}

type Results struct {
	ConversionMissing bool          `json:"conversion_missing,omitempty"`
	Terms             []TermResults `json:"terms"`
	EarnedCredits     int           `json:"earned_credits"`
	GradedCredits     int           `json:"graded_credits"`
	CumulativeGPA     *float64      `json:"cumulative_gpa"`
}

// RosterEntry is a student actively enrolled in a lecturer's section.
type RosterEntry struct {
	EnrollmentID       int64      `json:"enrollment_id,string"`
	EnrollmentPublicID *string    `json:"enrollment_public_id,omitempty"`
	StudentID          int64      `json:"student_id,string"`
	StudentPublicID    *string    `json:"student_public_id,omitempty"`
	InstitutionalID    *string    `json:"institutional_id"`
	FullName           string     `json:"full_name"`
	Email              string     `json:"email"`
	Score              *float64   `json:"score"`
	GradedAt           *time.Time `json:"graded_at"`
}

type GradeInput struct {
	EnrollmentID int64   `json:"enrollment_id,string"`
	Score        float64 `json:"score"`
}

// GradeRevision is one saved score in an enrollment's grade history.
type GradeRevision struct {
	Component     *string   `json:"component,omitempty"`
	PreviousScore *float64  `json:"previous_score,omitempty"`
	ID            int64     `json:"id,string"`
	EnrollmentID  int64     `json:"enrollment_id,string"`
	StudentID     int64     `json:"student_id,string"`
	FullName      string    `json:"full_name"`
	Score         float64   `json:"score"`
	GradedBy      Lecturer  `json:"graded_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// SectionLecturer is one teaching assignment on a section.
type SectionLecturer struct {
	Lecturer
	Role       TeachingRole `json:"role"`
	AssignedAt time.Time    `json:"assigned_at"`
}

// LecturerAssignment is one entry of a section's requested teaching staff.
type LecturerAssignment struct {
	LecturerID int64        `json:"lecturer_id,string"`
	Role       TeachingRole `json:"role"`
}
