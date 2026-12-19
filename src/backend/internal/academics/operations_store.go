package academics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const operationColumns = `id::text, student_id, section_id, action, status, error_code, enrollment_id, accepted_at, settled_at`

func scanOperation(row pgx.Row) (Operation, error) {
	var op Operation
	var settled time.Time
	err := row.Scan(&op.ID, &op.studentID, &op.SectionID, &op.Action, &op.Status, &op.ErrorCode,
		&op.enrollmentID, &op.AcceptedAt, &settled)
	op.SettledAt = &settled
	return op, err
}

// operation returns a settled operation, or pgx.ErrNoRows.
func (s *Store) operation(ctx context.Context, q pgx.Tx, id string) (Operation, error) {
	query := "SELECT " + operationColumns + " FROM operations WHERE id = $1"
	var row pgx.Row
	if q != nil {
		row = q.QueryRow(ctx, query, id)
	} else {
		row = s.db.QueryRow(ctx, query, id)
	}
	return scanOperation(row)
}

// operationByKey returns the student's settled operation with the
// idempotency key, or pgx.ErrNoRows.
func (s *Store) operationByKey(ctx context.Context, tx pgx.Tx, studentID int64, key string) (Operation, error) {
	query := "SELECT " + operationColumns + " FROM operations WHERE student_id = $1 AND idempotency_key = $2"
	if tx != nil {
		return scanOperation(tx.QueryRow(ctx, query, studentID, key))
	}
	return scanOperation(s.db.QueryRow(ctx, query, studentID, key))
}

// insertOperation records a settled operation. The student row must be
// locked, which keeps sequence numbers per student and section unique.
func (s *Store) insertOperation(ctx context.Context, tx pgx.Tx, c Claim, action string, status OperationStatus,
	code *string, enrollmentID *int64, releasePending bool) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO operations (id, student_id, section_id, idempotency_key, action, sequence_no, status,
			error_code, enrollment_id, accepted_at, settled_at, seat_release_pending)
		SELECT $1, $2, $3, $4, $5, coalesce(max(sequence_no), 0) + 1, $6, $7, $8, $9, greatest($9, now()), $10
		FROM operations WHERE student_id = $2 AND section_id = $3`,
		c.OperationID, c.StudentID, c.SectionID, c.IdempotencyKey, action, status, code, enrollmentID, c.AcceptedAt, releasePending)
	if err != nil {
		return fmt.Errorf("record operation %s: %w", c.OperationID, err)
	}
	return nil
}

// recordRejection keeps the receipt of a claim the worker refused. A retry
// finds the receipt and records nothing.
func (s *Store) recordRejection(ctx context.Context, c Claim, code string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		if _, _, err := s.lockUser(ctx, tx, c.StudentID); err != nil {
			return err
		}
		if _, err := s.operation(ctx, tx, c.OperationID); !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return s.insertOperation(ctx, tx, c, ActionAdd, OperationRejected, &code, nil, false)
	})
}

// activeEnrollmentIn returns the student's active enrollment in the section,
// or pgx.ErrNoRows.
func (s *Store) activeEnrollmentIn(ctx context.Context, tx pgx.Tx, studentID, sectionID int64) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `
		SELECT id FROM enrollments WHERE student_id = $1 AND section_id = $2 AND status = 'enrolled'`,
		studentID, sectionID).Scan(&id)
	return id, err
}

// seatHolders lists the students actively enrolled in the section.
func (s *Store) seatHolders(ctx context.Context, tx pgx.Tx, sectionID int64) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		SELECT student_id FROM enrollments WHERE section_id = $1 AND status = 'enrolled' ORDER BY student_id`, sectionID)
	if err != nil {
		return nil, fmt.Errorf("list seat holders of section %d: %w", sectionID, err)
	}
	holders, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("list seat holders of section %d: %w", sectionID, err)
	}
	return holders, nil
}

// lockPendingRelease lets the HTTP process and competing workers pick up
// different committed drops without racing to complete the same receipt.
func (s *Store) lockPendingRelease(ctx context.Context, tx pgx.Tx, requestedID *string) (string, int64, error) {
	var id string
	var sectionID int64
	err := tx.QueryRow(ctx, `
		SELECT id::text, section_id FROM operations
		WHERE seat_release_pending AND ($1::uuid IS NULL OR id = $1)
		ORDER BY accepted_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, requestedID).Scan(&id, &sectionID)
	return id, sectionID, err
}

// openSections lists the sections whose registration has not closed.
func (s *Store) openSections(ctx context.Context) ([]int64, error) {
	rows, err := s.db.Query(ctx, `
		SELECT s.id FROM sections s JOIN terms t ON t.id = s.term_id
		WHERE t.registration_closes_at > now() OR EXISTS (
			SELECT 1 FROM registration_windows w WHERE w.term_id = t.id AND w.closes_at > now()
		) ORDER BY s.id`)
	if err != nil {
		return nil, fmt.Errorf("list open sections: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("list open sections: %w", err)
	}
	return ids, nil
}

// readOnly runs fn in a read-only transaction.
func (s *Store) readOnly(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
