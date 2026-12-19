package academics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Register asks for a seat in the section (UC-03). The rules are checked
// first, then the seat engine claims the seat atomically and the operation
// stays PENDING until the write-behind worker commits the enrollment
// (ADR-007, BR-08). Without a seat engine the enrollment commits at once.
// A repeated idempotency key returns the operation it started.
func (s *Service) Register(ctx context.Context, studentID, sectionID int64, key string) (Operation, error) {
	key = strings.TrimSpace(key)
	if key == "" || utf8.RuneCountInString(key) > maxIdempotencyKeyLength {
		return Operation{}, ErrIdempotencyKey
	}
	if op, err := s.store.operationByKey(ctx, nil, studentID, key); err == nil {
		return s.replayRegistration(ctx, op, sectionID)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Operation{}, err
	}
	if s.seats != nil {
		id, err := s.seats.ByKey(ctx, studentID, key)
		if err != nil {
			slog.ErrorContext(ctx, "read seat idempotency key", "error", err)
			return Operation{}, ErrSeatsUnavailable
		}
		if id != "" {
			return s.replaySeatClaim(ctx, studentID, sectionID, id)
		}
	}

	claim := Claim{OperationID: uuid.NewString(), StudentID: studentID, SectionID: sectionID,
		IdempotencyKey: key, AcceptedAt: s.now()}
	var conflicts []Conflict
	err := s.store.readOnly(ctx, func(tx pgx.Tx) error {
		sec, err := s.checkClaim(ctx, tx, claim)
		if err != nil {
			return err
		}
		claim.Capacity = sec.Capacity
		// Overlaps only warn the student (BR-03, ADR-004).
		conflicts, err = s.store.scheduleConflicts(ctx, tx, studentID, sectionID)
		return err
	})
	if err != nil {
		return Operation{}, err
	}

	var op Operation
	if s.seats == nil {
		if op, err = s.persistClaim(ctx, claim); err != nil {
			return Operation{}, err
		}
		if op, err = s.withEnrollment(ctx, op); err != nil {
			return Operation{}, err
		}
	} else {
		if op, err = s.reserve(ctx, claim); err != nil {
			return Operation{}, err
		}
	}
	if len(conflicts) > 0 {
		warning := WarningConflictDetected
		op.Warning, op.Conflicts = &warning, conflicts
	}
	return op, nil
}

// checkClaim applies the registration rules without taking locks. The
// worker applies them again under the student and section locks.
func (s *Service) checkClaim(ctx context.Context, tx pgx.Tx, c Claim) (lockedSection, error) {
	var role string
	var active bool
	if err := tx.QueryRow(ctx, "SELECT role, is_active FROM users WHERE id = $1", c.StudentID).Scan(&role, &active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return lockedSection{}, ErrNotStudent
		}
		return lockedSection{}, fmt.Errorf("read user %d: %w", c.StudentID, err)
	}
	if role != "STUDENT" || !active {
		return lockedSection{}, ErrNotStudent
	}
	sec, err := s.store.readSection(ctx, tx, c.SectionID, false)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedSection{}, ErrSectionNotFound
	}
	if err != nil {
		return lockedSection{}, err
	}
	return sec, s.checkAddRules(ctx, tx, sec, c, "")
}

func (s *Service) checkAddRules(ctx context.Context, tx pgx.Tx, sec lockedSection, c Claim, action string) error {
	if err := s.checkRegistrationPolicy(ctx, tx, sec, c, action); err != nil {
		return err
	}
	if enrolled, err := s.store.activelyEnrolled(ctx, tx, c.StudentID, c.SectionID); err != nil {
		return err
	} else if enrolled {
		return ErrAlreadyEnrolled
	}
	if taken, err := s.store.enrolledInCourse(ctx, tx, c.StudentID, sec.CourseID, sec.TermID, c.SectionID); err != nil {
		return err
	} else if taken {
		return ErrCourseTaken
	}
	return nil
}

// reserve claims the seat in the engine, loading the section's seats from
// PostgreSQL the first time they are needed.
func (s *Service) reserve(ctx context.Context, c Claim) (Operation, error) {
	for attempt := 0; attempt < 2; attempt++ {
		outcome, id, err := s.seats.Reserve(ctx, c)
		if err != nil {
			slog.ErrorContext(ctx, "reserve seat", "error", err)
			return Operation{}, ErrSeatsUnavailable
		}
		switch outcome {
		case Reserved:
			return Operation{ID: id, Action: ActionAdd, Status: OperationPending, SectionID: c.SectionID,
				AcceptedAt: c.AcceptedAt, studentID: c.StudentID}, nil
		case ReservedEarlier:
			return s.replaySeatClaim(ctx, c.StudentID, c.SectionID, id)
		case CapacityExceeded:
			return Operation{}, ErrSectionFull
		case DuplicateEnrollment:
			return Operation{}, ErrAlreadyEnrolled
		case SeatsNotLoaded:
			if err := s.loadMissingSeats(ctx, c.SectionID); err != nil {
				slog.ErrorContext(ctx, "load seats", "section_id", c.SectionID, "error", err)
				return Operation{}, ErrSeatsUnavailable
			}
		default:
			return Operation{}, fmt.Errorf("reserve seat: unexpected outcome %q", outcome)
		}
	}
	return Operation{}, ErrSeatsUnavailable
}

// Concurrent first requests for one section need only one locked snapshot.
// A caller may leave without cancelling the load for the other waiters.
func (s *Service) loadMissingSeats(ctx context.Context, sectionID int64) error {
	result := s.seatLoads.DoChan(strconv.FormatInt(sectionID, 10), func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		return nil, s.loadSeats(loadCtx, sectionID)
	})
	select {
	case <-ctx.Done():
		return ctx.Err()
	case loaded := <-result:
		return loaded.Err
	}
}

func (s *Service) loadSeats(ctx context.Context, sectionID int64) error {
	return s.store.withTx(ctx, func(tx pgx.Tx) error {
		return s.reconcileSeats(ctx, tx, sectionID, 0, "")
	})
}

// Hold the same lock used by add/drop until Redis has applied the committed
// snapshot. Incoming Lua reservations continue and are merged atomically.
func (s *Service) reconcileSeats(ctx context.Context, tx pgx.Tx, sectionID, studentID int64, operationID string) error {
	if _, err := s.store.lockSection(ctx, tx, sectionID); err != nil {
		return err
	}
	holders, err := s.store.seatHolders(ctx, tx, sectionID)
	if err != nil {
		return err
	}
	var version int64
	if err := tx.QueryRow(ctx, "SELECT nextval('seat_reconcile_version')").Scan(&version); err != nil {
		return err
	}
	return s.seats.Reconcile(ctx, sectionID, version, holders, studentID, operationID)
}

// LoadSeats refreshes committed seats in sections whose registration has
// not closed, preserving live claims (reconcile_seats, ADR-007).
func (s *Service) LoadSeats(ctx context.Context) error {
	if s.seats == nil {
		return nil
	}
	ids, err := s.store.openSections(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.loadSeats(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// persistClaim commits the enrollment and its operation receipt with the
// rules checked again under the student and section locks. The registration
// window is judged at the time the claim was accepted. A claim persisted
// earlier returns its receipt.
func (s *Service) persistClaim(ctx context.Context, c Claim) (Operation, error) {
	receiptID := c.OperationID
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		role, active, err := s.store.lockUser(ctx, tx, c.StudentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotStudent
		}
		if err != nil {
			return err
		}
		if _, err := s.store.operation(ctx, tx, c.OperationID); err == nil {
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if s.seats == nil {
			if earlier, err := s.store.operationByKey(ctx, tx, c.StudentID, c.IdempotencyKey); err == nil {
				if earlier.SectionID != c.SectionID || earlier.Action != ActionAdd {
					return ErrIdempotencyReuse
				}
				receiptID = earlier.ID
				return nil
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		if role != "STUDENT" || !active {
			return ErrNotStudent
		}
		sec, err := s.store.lockSection(ctx, tx, c.SectionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSectionNotFound
		}
		if err != nil {
			return err
		}
		if err := s.checkAddRules(ctx, tx, sec, c, ActionAdd); err != nil {
			return err
		}
		// PostgreSQL stays the last guard against over-allocation (NFR-04)
		// if the engine's count ever drifts below the committed one.
		if seatsTaken, err := s.store.countActive(ctx, tx, c.SectionID); err != nil {
			return err
		} else if seatsTaken >= sec.Capacity {
			return ErrSectionFull
		}
		// Reuse the enrollment identity. Operation receipts and versioned events
		// preserve each add and drop independently.
		state, err := s.store.insertEnrollment(ctx, tx, c.StudentID, c.SectionID)
		if err != nil {
			return err
		}
		if err := state.appendEvent(ctx, tx, "registration.enrollment.created", state.RegisteredAt); err != nil {
			return err
		}
		return s.store.insertOperation(ctx, tx, c, ActionAdd, OperationCommitted, nil, &state.ID, false)
	})
	if err != nil {
		return Operation{}, err
	}
	return s.store.operation(ctx, nil, receiptID)
}

// RunSeatWriter persists claimed seats until ctx ends: the write-behind
// worker of ADR-007. A claim that fails for a transient reason stays queued
// and is retried; a claim the rules refuse is recorded as REJECTED and its
// seat is given back once.
func (s *Service) RunSeatWriter(ctx context.Context, worker string) {
	refreshAt := time.Now().Add(30 * time.Second)
	for ctx.Err() == nil {
		for range 16 {
			found, err := s.releaseDroppedSeat(ctx, nil)
			if err != nil && ctx.Err() == nil {
				slog.ErrorContext(ctx, "retry dropped seat release", "error", err)
			}
			if !found || err != nil {
				break
			}
		}
		if time.Now().After(refreshAt) {
			if err := s.LoadSeats(ctx); err != nil && ctx.Err() == nil {
				slog.ErrorContext(ctx, "refresh committed seats", "error", err)
			}
			refreshAt = time.Now().Add(30 * time.Second)
		}
		if err := s.WriteNextSeat(ctx, worker); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "persist seat claim", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
		}
	}
}

// WriteNextSeat persists the next queued claim, if one arrives within about
// a second.
func (s *Service) WriteNextSeat(ctx context.Context, worker string) error {
	messageID, operationID, err := s.seats.Next(ctx, worker)
	if err != nil || messageID == "" {
		return err
	}
	if err := s.settle(ctx, operationID); err != nil {
		return err
	}
	return s.seats.Ack(ctx, messageID)
}

func (s *Service) settle(ctx context.Context, operationID string) error {
	claim, ok, err := s.seats.Pending(ctx, operationID)
	if err != nil {
		return err
	}
	if !ok {
		op, err := s.store.operation(ctx, nil, operationID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("accepted seat operation %s has neither claim data nor a database receipt", operationID)
		}
		if err != nil {
			return err
		}
		return s.store.withTx(ctx, func(tx pgx.Tx) error {
			return s.reconcileSeats(ctx, tx, op.SectionID, op.studentID, op.ID)
		})
	}
	op, err := s.persistClaim(ctx, claim.Claim)
	if code, refused := errorCode(err); refused {
		if err := s.store.recordRejection(ctx, claim.Claim, code); err != nil {
			return err
		}
		op = Operation{Status: OperationRejected, ErrorCode: &code}
	} else if err != nil {
		return err
	}
	if err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		return s.reconcileSeats(ctx, tx, claim.SectionID, claim.StudentID, operationID)
	}); err != nil {
		return err
	}
	if op.Status == OperationRejected {
		return s.seats.Settle(ctx, claim.Claim, OperationRejected, *op.ErrorCode, 0)
	}
	return s.seats.Settle(ctx, claim.Claim, OperationCommitted, "", *op.enrollmentID)
}

func (s *Service) replaySeatClaim(ctx context.Context, studentID, sectionID int64, operationID string) (Operation, error) {
	op, err := s.Operation(ctx, studentID, operationID)
	if err != nil {
		slog.ErrorContext(ctx, "replay accepted seat", "operation_id", operationID, "error", err)
		return Operation{}, ErrSeatsUnavailable
	}
	if op.SectionID != sectionID || op.Action != ActionAdd {
		return Operation{}, ErrIdempotencyReuse
	}
	return op, nil
}

func (s *Service) replayRegistration(ctx context.Context, op Operation, sectionID int64) (Operation, error) {
	if op.SectionID != sectionID || op.Action != ActionAdd {
		return Operation{}, ErrIdempotencyReuse
	}
	return s.withEnrollment(ctx, op)
}

// Operation returns the student's registration operation: its receipt once
// settled, or the pending claim.
func (s *Service) Operation(ctx context.Context, studentID int64, id string) (Operation, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Operation{}, ErrOperationNotFound
	}
	op, err := s.store.operation(ctx, nil, id)
	if errors.Is(err, pgx.ErrNoRows) && s.seats != nil {
		claim, ok, err := s.seats.Pending(ctx, id)
		if err != nil {
			return Operation{}, err
		}
		if !ok {
			return Operation{}, ErrOperationNotFound
		}
		op = Operation{ID: id, Action: ActionAdd, Status: claim.Status, SectionID: claim.SectionID,
			AcceptedAt: claim.AcceptedAt, SettledAt: claim.SettledAt, studentID: claim.StudentID}
		if claim.ErrorCode != "" {
			op.ErrorCode = &claim.ErrorCode
		}
		if claim.EnrollmentID > 0 {
			op.enrollmentID = &claim.EnrollmentID
		}
	} else if errors.Is(err, pgx.ErrNoRows) {
		return Operation{}, ErrOperationNotFound
	} else if err != nil {
		return Operation{}, err
	}
	if op.studentID != studentID {
		return Operation{}, ErrOperationNotFound
	}
	return s.withEnrollment(ctx, op)
}

func (s *Service) withEnrollment(ctx context.Context, op Operation) (Operation, error) {
	if op.Status != OperationCommitted || op.enrollmentID == nil || op.Action != ActionAdd {
		return op, nil
	}
	enrollment, err := s.store.enrollmentByID(ctx, *op.enrollmentID)
	if err != nil {
		return Operation{}, err
	}
	op.Enrollment = &enrollment
	return op, nil
}

// Drop ends the student's active enrollment in the section while the
// term's registration window is open (UC-04). Graded enrollments cannot be
// dropped. The seat returns to the engine only after the drop commits
// (BR-08).
func (s *Service) Drop(ctx context.Context, studentID, sectionID int64) (Enrollment, error) {
	return s.DropWithKey(ctx, studentID, sectionID, uuid.NewString())
}

// DropWithKey returns the original cancellation even after the student
// reactivates the same enrollment. Serialize retries under the student lock.
func (s *Service) DropWithKey(ctx context.Context, studentID, sectionID int64, key string) (Enrollment, error) {
	key = strings.TrimSpace(key)
	if key == "" || utf8.RuneCountInString(key) > maxIdempotencyKeyLength {
		return Enrollment{}, ErrIdempotencyKey
	}
	var snapshot Enrollment
	claim := Claim{OperationID: uuid.NewString(), StudentID: studentID, SectionID: sectionID,
		IdempotencyKey: "drop:" + uuid.NewString(), AcceptedAt: s.now()}
	var enrollmentID int64
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		role, active, err := s.store.lockUser(ctx, tx, studentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotStudent
		}
		if err != nil {
			return err
		}
		if role != "STUDENT" || !active {
			return ErrNotStudent
		}
		var priorSection int64
		err = tx.QueryRow(ctx, "SELECT id::text, section_id, drop_response FROM operations WHERE student_id=$1 AND drop_key=$2", studentID, key).Scan(&claim.OperationID, &priorSection, &snapshot)
		if err == nil {
			if priorSection != sectionID {
				return ErrIdempotencyReuse
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		sec, err := s.store.lockSection(ctx, tx, sectionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSectionNotFound
		}
		if err != nil {
			return err
		}
		if err := s.checkRegistrationPolicy(ctx, tx, sec, claim, ActionDrop); err != nil {
			return err
		}
		enrollmentID, err = s.store.activeEnrollmentIn(ctx, tx, studentID, sectionID)
		if errors.Is(err, pgx.ErrNoRows) {
			var dropped bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (
				SELECT 1 FROM enrollments WHERE student_id = $1 AND section_id = $2 AND status = 'cancelled')`,
				studentID, sectionID).Scan(&dropped); err != nil {
				return err
			}
			if dropped {
				return ErrAlreadyCancelled
			}
			return ErrEnrollmentNotFound
		}
		if err != nil {
			return err
		}
		if graded, err := s.store.hasGrade(ctx, tx, enrollmentID); err != nil {
			return err
		} else if graded {
			return ErrAlreadyGraded
		}
		state, err := s.store.cancelEnrollment(ctx, tx, enrollmentID)
		if err != nil {
			return err
		}
		if err := state.appendEvent(ctx, tx, "registration.enrollment.cancelled", *state.CancelledAt); err != nil {
			return err
		}
		if err := s.store.insertOperation(ctx, tx, claim, ActionDrop, OperationCommitted, nil, &enrollmentID, s.seats != nil); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, enrollmentQuery+" WHERE e.id=$1", enrollmentID)
		if err != nil {
			return err
		}
		snapshot, err = pgx.CollectExactlyOneRow(rows, scanEnrollment)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE operations SET drop_key=$2,drop_response=$3 WHERE id=$1", claim.OperationID, key, snapshot)
		return err
	})
	if err != nil {
		return Enrollment{}, err
	}
	if s.seats != nil {
		if _, err := s.releaseDroppedSeat(ctx, &claim.OperationID); err != nil {
			slog.ErrorContext(ctx, "release dropped seat", "section_id", sectionID, "error", err)
		}
	}
	return snapshot, nil
}

// releaseDroppedSeat leaves the durable marker set on any failure. A
// retry uses the latest committed holders, including any re-enrollment.
func (s *Service) releaseDroppedSeat(ctx context.Context, requestedID *string) (bool, error) {
	var found bool
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		id, sectionID, err := s.store.lockPendingRelease(ctx, tx, requestedID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if err := s.reconcileSeats(ctx, tx, sectionID, 0, ""); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE operations SET seat_release_pending = false WHERE id = $1", id)
		return err
	})
	return found, err
}
