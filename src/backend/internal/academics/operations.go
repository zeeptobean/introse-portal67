package academics

import (
	"context"
	"errors"
	"time"
)

// OperationStatus is the state of an asynchronous registration operation
// (SM-01). PENDING lives only in the seat engine; COMMITTED and REJECTED are
// settled and kept as a durable receipt in the operations table.
type OperationStatus string

const (
	OperationPending   OperationStatus = "PENDING"
	OperationCommitted OperationStatus = "COMMITTED"
	OperationRejected  OperationStatus = "REJECTED"
)

const (
	ActionAdd  = "ADD"
	ActionDrop = "DROP"
)

const maxIdempotencyKeyLength = 100

var (
	ErrOperationNotFound = errors.New("registration operation not found")
	ErrIdempotencyKey    = errors.New("idempotency_key is required and must be at most 100 characters")
	// ErrSeatsUnavailable means the seat engine could not take the claim; the
	// student may retry with the same idempotency key.
	ErrSeatsUnavailable = errors.New("seat reservation is temporarily unavailable; try again")
)

// Operation is a registration command and its outcome.
type Operation struct {
	ID         string          `json:"operation_id"`
	Action     string          `json:"action"`
	Status     OperationStatus `json:"status"`
	SectionID  int64           `json:"section_id,string"`
	ErrorCode  *string         `json:"error_code"`
	AcceptedAt time.Time       `json:"accepted_at"`
	SettledAt  *time.Time      `json:"settled_at"`
	// Enrollment is present once an ADD operation is COMMITTED.
	Enrollment *Enrollment `json:"enrollment,omitempty"`
	// Warning and Conflicts flag timetable overlaps at submission. They are
	// advisory and never block registration (BR-03, ADR-004).
	Warning   *string    `json:"warning,omitempty"`
	Conflicts []Conflict `json:"conflicts,omitempty"`

	studentID    int64
	enrollmentID *int64
}

// Claim is a seat reservation that waits for the write-behind worker.
type Claim struct {
	OperationID    string
	StudentID      int64
	SectionID      int64
	Capacity       int32
	IdempotencyKey string
	AcceptedAt     time.Time
}

// ReserveOutcome is the answer of the seat engine to a claim.
type ReserveOutcome string

const (
	Reserved            ReserveOutcome = "RESERVED"
	ReservedEarlier     ReserveOutcome = "EXISTING"
	CapacityExceeded    ReserveOutcome = "CAPACITY_EXCEEDED"
	DuplicateEnrollment ReserveOutcome = "DUPLICATE_ENROLLMENT"
	SeatsNotLoaded      ReserveOutcome = "NOT_READY"
)

// PendingClaim is a claim as the seat engine recorded it.
type PendingClaim struct {
	Claim
	Status       OperationStatus
	ErrorCode    string
	EnrollmentID int64
	SettledAt    *time.Time
}

// SeatEngine is the SeatMutationPort of PA3: it claims and releases section
// seats atomically outside PostgreSQL (ADR-007) and queues each claim for the
// write-behind worker.
type SeatEngine interface {
	// Reserve claims a seat and records the pending operation in one atomic
	// step. ReservedEarlier returns the operation ID already recorded for the
	// claim's idempotency key.
	Reserve(ctx context.Context, claim Claim) (ReserveOutcome, string, error)
	// Release gives a seat back once per operation.
	Release(ctx context.Context, sectionID, studentID int64, operationID string) error
	// Load sets a section's seats from PostgreSQL unless they are already
	// loaded.
	Load(ctx context.Context, sectionID int64, taken int32, holders []int64) error
	// Pending returns a claim the engine still knows about.
	Pending(ctx context.Context, operationID string) (PendingClaim, bool, error)
	// Settle records the outcome of a claim.
	Settle(ctx context.Context, operationID string, status OperationStatus, errorCode string, enrollmentID int64) error
	// Next waits for the next claim to persist. An empty ID means none came.
	Next(ctx context.Context, worker string) (messageID, operationID string, err error)
	// Ack removes a persisted claim from the queue.
	Ack(ctx context.Context, messageID string) error
}

// errorCode names a rule that refused an operation (PA4 TC-13, TC-14).
func errorCode(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrSectionFull):
		return "SECTION_CAPACITY_EXCEEDED", true
	case errors.Is(err, ErrAlreadyEnrolled):
		return "DUPLICATE_ENROLLMENT", true
	case errors.Is(err, ErrCourseTaken):
		return "DUPLICATE_COURSE_ENROLLMENT", true
	case errors.Is(err, ErrRegistrationNotOpen), errors.Is(err, ErrRegistrationClosed):
		return "REGISTRATION_WINDOW_CLOSED", true
	case errors.Is(err, ErrNotStudent):
		return "NOT_ELIGIBLE", true
	case errors.Is(err, ErrSectionNotFound):
		return "SECTION_NOT_FOUND", true
	}
	return "", false
}
