package documents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
)

// Service owns business rules and transaction boundaries for student requests
// and their review (SM-03, BR-15, BR-16).
type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

// Submit creates a SUBMITTED request with its first revision and history
// event in one transaction.
func (s *Service) Submit(ctx context.Context, student auth.User, in SubmitInput) (Request, error) {
	if student.Role != auth.RoleStudent {
		return Request{}, ErrForbidden
	}
	in.Purpose = strings.TrimSpace(in.Purpose)
	if !in.RequestType.valid() {
		return Request{}, &ValidationError{Message: "request_type_code must be one of the supported request types"}
	}
	if err := validateText("purpose", in.Purpose); err != nil {
		return Request{}, err
	}
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	if utf8.RuneCountInString(in.IdempotencyKey) > 100 {
		return Request{}, &ValidationError{Message: "idempotency_key must be at most 100 characters"}
	}
	if err := validateEvidence(in.Fields, in.Attachments); err != nil {
		return Request{}, err
	}
	var digest []byte
	if in.IdempotencyKey != "" {
		var err error
		digest, err = submissionHash(in)
		if err != nil {
			return Request{}, err
		}
	}

	var id int64
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if in.IdempotencyKey != "" {
			var active bool
			err := tx.QueryRow(ctx, "SELECT role = 'STUDENT' AND is_active FROM users WHERE id = $1 FOR UPDATE", student.ID).Scan(&active)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
				return ErrForbidden
			}
			if err != nil {
				return err
			}
			var saved []byte
			err = tx.QueryRow(ctx, `
				SELECT id, submission_hash FROM document_requests WHERE student_id = $1 AND idempotency_key = $2`,
				student.ID, in.IdempotencyKey).Scan(&id, &saved)
			if err == nil {
				if !bytes.Equal(saved, digest) {
					return ErrRequestKeyReuse
				}
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		var err error
		id, err = s.store.insertRequest(ctx, tx, student.ID, in, digest)
		if err != nil {
			return err
		}
		if err := checkEvidencePolicy(ctx, tx, in.RequestType, in.Fields, in.Attachments); err != nil {
			return err
		}
		if err := s.store.insertRevision(ctx, tx, id, 1, in.Purpose, in.Fields, in.Attachments); err != nil {
			return err
		}
		return s.store.insertEvent(ctx, tx, id, student.ID, nil, StatusSubmitted, nil)
	})
	if err != nil {
		return Request{}, err
	}
	return s.withHistory(ctx, id)
}

// Mine returns the student's own requests, newest first.
func (s *Service) Mine(ctx context.Context, student auth.User) ([]Request, error) {
	if student.Role != auth.RoleStudent {
		return nil, ErrForbidden
	}
	return s.store.listRequests(ctx, &student.ID, nil, false)
}

// Queue returns the requests waiting for staff, oldest first.
func (s *Service) Queue(ctx context.Context, staff auth.User) ([]Request, error) {
	if staff.Role != auth.RoleAffairsStaff {
		return nil, ErrForbidden
	}
	return s.store.listRequests(ctx, nil, queueStatuses, true)
}

// List returns every request for student affairs staff, newest first,
// optionally in one status.
func (s *Service) List(ctx context.Context, staff auth.User, status *Status) ([]Request, error) {
	if staff.Role != auth.RoleAffairsStaff {
		return nil, ErrForbidden
	}
	var statuses []Status
	if status != nil {
		if !status.valid() {
			return nil, &ValidationError{Message: "status must be a request status"}
		}
		statuses = []Status{*status}
	}
	return s.store.listRequests(ctx, nil, statuses, false)
}

// Get returns a request with its history and revisions. A student may only
// read their own requests.
func (s *Service) Get(ctx context.Context, viewer auth.User, id int64) (Request, error) {
	if viewer.Role != auth.RoleStudent && viewer.Role != auth.RoleAffairsStaff {
		return Request{}, ErrForbidden
	}
	r, err := s.withHistory(ctx, id)
	if err != nil {
		return Request{}, err
	}
	if viewer.Role == auth.RoleStudent && r.Student.ID != viewer.ID {
		return Request{}, ErrForbidden
	}
	return r, nil
}

// Revise sends the information staff asked for. The request gets a new
// revision, keeps its earlier ones, and returns to SUBMITTED (BR-16).
func (s *Service) Revise(ctx context.Context, student auth.User, id int64, in ReviseInput) (Request, error) {
	if student.Role != auth.RoleStudent {
		return Request{}, ErrForbidden
	}
	in.Purpose = strings.TrimSpace(in.Purpose)
	if err := validateText("purpose", in.Purpose); err != nil {
		return Request{}, err
	}
	if in.Version <= 0 {
		return Request{}, &ValidationError{Message: "version is required"}
	}
	if err := validateEvidence(in.Fields, in.Attachments); err != nil {
		return Request{}, err
	}

	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.store.lockRequest(ctx, tx, id)
		if err != nil {
			return err
		}
		if current.studentID != student.ID {
			return ErrForbidden
		}
		if current.version != in.Version {
			return staleVersion(current)
		}
		if current.status != StatusRequiresInformation {
			return &ConflictError{Message: "staff have not asked for more information", Current: current.status, Version: current.version}
		}
		if err := checkEvidencePolicy(ctx, tx, current.requestType, in.Fields, in.Attachments); err != nil {
			return err
		}
		if err := s.store.revise(ctx, tx, id, in); err != nil {
			return err
		}
		return s.store.insertEvent(ctx, tx, id, student.ID, &current.status, StatusSubmitted, nil)
	})
	if err != nil {
		return Request{}, err
	}
	return s.withHistory(ctx, id)
}

// Review moves a request along SM-03 for student affairs staff. The request
// row stays locked while the version is checked, so of two staff members
// deciding the same version only the first succeeds.
func (s *Service) Review(ctx context.Context, staff auth.User, id int64, in ReviewInput) (Request, error) {
	if staff.Role != auth.RoleAffairsStaff {
		return Request{}, ErrForbidden
	}
	if in.PickupDate != nil {
		if _, err := time.Parse(time.DateOnly, *in.PickupDate); err != nil || in.Status != StatusApproved || strings.HasPrefix(*in.PickupDate, "0000-") {
			return Request{}, &ValidationError{Message: "pickup_date requires approval and a valid YYYY-MM-DD date"}
		}
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if !in.Status.valid() {
		return Request{}, &ValidationError{Message: "status must be a request status"}
	}
	if in.Version <= 0 {
		return Request{}, &ValidationError{Message: "version is required"}
	}
	var reason *string
	if needsReason(in.Status) || in.Reason != "" {
		if err := validateText("reason", in.Reason); err != nil {
			return Request{}, err
		}
		reason = &in.Reason
	}

	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		current, err := s.store.lockRequest(ctx, tx, id)
		if err != nil {
			return err
		}
		if current.version != in.Version {
			return staleVersion(current)
		}
		if !slices.Contains(staffTransitions[current.status], in.Status) {
			return &ConflictError{
				Message: fmt.Sprintf("a %s request cannot move to %s", current.status, in.Status),
				Current: current.status, Version: current.version,
			}
		}
		if err := s.store.updateStatus(ctx, tx, id, in.Status, in.PickupDate); err != nil {
			return err
		}
		return s.store.insertEvent(ctx, tx, id, staff.ID, &current.status, in.Status, reason)
	})
	if err != nil {
		return Request{}, err
	}
	return s.withHistory(ctx, id)
}

func staleVersion(current lockedRequest) error {
	return &ConflictError{
		Message: "the request changed since you opened it; reload it and try again",
		Current: current.status, Version: current.version,
	}
}

func (s *Service) withHistory(ctx context.Context, id int64) (Request, error) {
	r, err := s.store.requestByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Request{}, ErrRequestNotFound
	}
	if err != nil {
		return Request{}, err
	}
	if r.History, err = s.store.history(ctx, id); err != nil {
		return Request{}, err
	}
	if r.Revisions, err = s.store.revisions(ctx, id); err != nil {
		return Request{}, err
	}
	return r, nil
}

func validateText(field, value string) error {
	if value == "" {
		return &ValidationError{Message: field + " is required"}
	}
	if utf8.RuneCountInString(value) > maxTextLength {
		return &ValidationError{Message: fmt.Sprintf("%s must be at most %d characters", field, maxTextLength)}
	}
	return nil
}
