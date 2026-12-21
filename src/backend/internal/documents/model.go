package documents

import (
	"errors"
	"slices"
	"time"
)

// RequestType is a code from affairs.request_types: the 14 administrative
// requests a student can file (PA3 UI-07).
type RequestType string

const (
	TypeEnrollmentVerification      RequestType = "ENROLLMENT_VERIFICATION"
	TypeMilitaryPostponement        RequestType = "MILITARY_POSTPONEMENT"
	TypeBankLoanConfirmation        RequestType = "BANK_LOAN_CONFIRMATION"
	TypeVisaSupportLetter           RequestType = "VISA_SUPPORT_LETTER"
	TypeIntroductionLetter          RequestType = "INTRODUCTION_LETTER"
	TypeAchievementConfirmation     RequestType = "ACHIEVEMENT_CONFIRMATION"
	TypeTrainingPointConfirmation   RequestType = "TRAINING_POINT_CONFIRMATION"
	TypeHealthInsuranceConfirmation RequestType = "HEALTH_INSURANCE_CONFIRMATION"
	TypeOfficialTranscript          RequestType = "OFFICIAL_TRANSCRIPT"
	TypeEnglishCertificate          RequestType = "ENGLISH_CERTIFICATE"
	TypeITCertificate               RequestType = "IT_CERTIFICATE"
	TypeTuitionExtension            RequestType = "TUITION_EXTENSION"
	TypeExamPostponement            RequestType = "EXAM_POSTPONEMENT"
	TypeOther                       RequestType = "OTHER"
)

// RequestTypes lists every supported request type in display order.
var RequestTypes = []RequestType{
	TypeEnrollmentVerification, TypeMilitaryPostponement, TypeBankLoanConfirmation, TypeVisaSupportLetter,
	TypeIntroductionLetter, TypeAchievementConfirmation, TypeTrainingPointConfirmation,
	TypeHealthInsuranceConfirmation, TypeOfficialTranscript, TypeEnglishCertificate, TypeITCertificate,
	TypeTuitionExtension, TypeExamPostponement, TypeOther,
}

func (t RequestType) valid() bool { return slices.Contains(RequestTypes, t) }

// Status is a state of the request lifecycle SM-03.
type Status string

const (
	StatusSubmitted           Status = "SUBMITTED"
	StatusUnderReview         Status = "UNDER_REVIEW"
	StatusRequiresInformation Status = "REQUIRES_INFORMATION"
	StatusApproved            Status = "APPROVED"
	StatusRejected            Status = "REJECTED"
	StatusCompleted           Status = "COMPLETED"
)

func (s Status) valid() bool {
	switch s {
	case StatusSubmitted, StatusUnderReview, StatusRequiresInformation, StatusApproved, StatusRejected, StatusCompleted:
		return true
	}
	return false
}

// staffTransitions are the changes staff may make (SM-03). A request that
// needs information goes back to SUBMITTED only when the student revises it
// (BR-16). REJECTED and COMPLETED are final.
var staffTransitions = map[Status][]Status{
	StatusSubmitted:   {StatusUnderReview},
	StatusUnderReview: {StatusRequiresInformation, StatusApproved, StatusRejected},
	StatusApproved:    {StatusCompleted},
}

// needsReason reports whether staff must explain a change to status.
func needsReason(s Status) bool {
	return s == StatusRequiresInformation || s == StatusApproved || s == StatusRejected
}

// queueStatuses are the states that wait for staff.
var queueStatuses = []Status{StatusSubmitted, StatusUnderReview}

const maxTextLength = 1000

var (
	ErrRequestNotFound = errors.New("request not found")
	ErrForbidden       = errors.New("permission denied")
	ErrRequestKeyReuse = errors.New("idempotency key was already used for a different request")
)

// ValidationError reports invalid request input.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// ConflictError reports a change that no longer applies: the request moved
// on since the caller read it, or its state does not allow the change.
type ConflictError struct {
	Message string
	Current Status
	Version int64
}

func (e *ConflictError) Error() string { return e.Message }

type Student struct {
	ID              int64   `json:"id,string"`
	InstitutionalID *string `json:"institutional_id"`
	FullName        string  `json:"full_name"`
	Email           string  `json:"email"`
}

// Request is a student request with its latest staff reason, if any.
// History and Revisions are only filled when a single request is loaded.
type Request struct {
	PickupDate   *string     `json:"pickup_date"`
	ID           int64       `json:"id,string"`
	PublicID     string      `json:"public_id"`
	TrackingCode string      `json:"tracking_code"`
	Student      Student     `json:"student"`
	RequestType  RequestType `json:"request_type_code"`
	Purpose      string      `json:"purpose"`
	Status       Status      `json:"status"`
	Version      int64       `json:"version"`
	SubmittedAt  time.Time   `json:"submitted_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	StaffReason  *string     `json:"staff_reason"`
	History      []Event     `json:"history,omitempty"`
	Revisions    []Revision  `json:"revisions,omitempty"`
}

type Actor struct {
	ID       int64  `json:"id,string"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

// Event is one status change in a request's history.
type Event struct {
	ID         int64     `json:"id,string"`
	Actor      Actor     `json:"actor"`
	FromStatus *Status   `json:"from_status"`
	ToStatus   Status    `json:"to_status"`
	Reason     *string   `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

// Revision is the purpose the student sent with a submission or with a
// revision after staff asked for information (BR-16).
type Revision struct {
	Number      int               `json:"revision_number"`
	Purpose     string            `json:"purpose"`
	SubmittedAt time.Time         `json:"submitted_at"`
	Fields      map[string]string `json:"fields,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
}

type Attachment struct {
	PublicID     string    `json:"public_id"`
	OriginalName string    `json:"original_name"`
	MIMEType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

type AttachmentInput struct {
	OriginalName string `json:"original_name"`
	MIMEType     string `json:"mime_type"`
	Content      []byte `json:"content_base64"`
}

type SubmitInput struct {
	RequestType    RequestType       `json:"request_type_code"`
	Purpose        string            `json:"purpose"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Fields         map[string]string `json:"fields,omitempty"`
	Attachments    []AttachmentInput `json:"attachments,omitempty"`
}

// ReviseInput is the information a student sends after staff asked for it.
type ReviseInput struct {
	Purpose     string            `json:"purpose"`
	Version     int64             `json:"version"`
	Fields      map[string]string `json:"fields,omitempty"`
	Attachments []AttachmentInput `json:"attachments,omitempty"`
}

// ReviewInput is a staff status change. Version is the request version the
// staff member reviewed.
type ReviewInput struct {
	PickupDate *string `json:"pickup_date"`
	Status     Status  `json:"status"`
	Version    int64   `json:"version"`
	Reason     string  `json:"reason"`
}
