package documents

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/dbx"
)

// Store holds the database dependency for student requests and their review.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return dbx.WithTx(ctx, s.db, fn)
}

// requestQuery selects requests with their student, the time of their last
// change and the latest reason staff gave.
const requestQuery = `
	SELECT r.id, r.public_id::text, r.tracking_code, u.id, u.institutional_id, u.full_name, u.email,
		r.request_type, r.purpose, r.status, r.version, r.submitted_at,
		coalesce(last.created_at, r.submitted_at), reason.comment, to_char(r.pickup_date,'YYYY-MM-DD')
	FROM document_requests r
	JOIN users u ON u.id = r.student_id
	LEFT JOIN LATERAL (
		SELECT max(e.created_at) AS created_at FROM document_request_events e WHERE e.document_request_id = r.id
	) last ON true
	LEFT JOIN LATERAL (
		SELECT e.comment FROM document_request_events e
		WHERE e.document_request_id = r.id AND e.comment IS NOT NULL
		ORDER BY e.created_at DESC, e.id DESC LIMIT 1
	) reason ON true`

func scanRequest(row pgx.CollectableRow) (Request, error) {
	var r Request
	err := row.Scan(&r.ID, &r.PublicID, &r.TrackingCode, &r.Student.ID, &r.Student.InstitutionalID, &r.Student.FullName, &r.Student.Email,
		&r.RequestType, &r.Purpose, &r.Status, &r.Version, &r.SubmittedAt, &r.UpdatedAt, &r.StaffReason, &r.PickupDate)
	return r, err
}

// listRequests returns requests, newest first unless oldestFirst. studentID
// restricts the list to one student and statuses to those states when set.
func (s *Store) listRequests(ctx context.Context, studentID *int64, statuses []Status, oldestFirst bool) ([]Request, error) {
	order := "DESC"
	if oldestFirst {
		order = "ASC"
	}
	var filter []string
	for _, status := range statuses {
		filter = append(filter, string(status))
	}
	rows, err := s.db.Query(ctx, requestQuery+`
		WHERE ($1::bigint IS NULL OR r.student_id = $1) AND ($2::text[] IS NULL OR r.status = ANY ($2))
		ORDER BY r.submitted_at `+order+`, r.id `+order, studentID, filter)
	if err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	requests, err := pgx.CollectRows(rows, scanRequest)
	if err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	if requests == nil {
		requests = []Request{}
	}
	return requests, nil
}

// requestByID returns pgx.ErrNoRows (wrapped) when the request does not exist.
func (s *Store) requestByID(ctx context.Context, id int64) (Request, error) {
	rows, err := s.db.Query(ctx, requestQuery+" WHERE r.id = $1", id)
	if err != nil {
		return Request{}, fmt.Errorf("find request %d: %w", id, err)
	}
	r, err := pgx.CollectExactlyOneRow(rows, scanRequest)
	if err != nil {
		return Request{}, fmt.Errorf("find request %d: %w", id, err)
	}
	return r, nil
}

func (s *Store) requestByPublicID(ctx context.Context, publicID string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, "SELECT id FROM document_requests WHERE public_id = $1::text::uuid", publicID).Scan(&id)
	return id, err
}

func (s *Store) requestByTrackingCode(ctx context.Context, code string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, "SELECT id FROM document_requests WHERE tracking_code = $1", code).Scan(&id)
	return id, err
}

func (s *Store) history(ctx context.Context, requestID int64) ([]Event, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.id, u.id, u.full_name, u.role, e.from_status, e.to_status, e.comment, e.created_at
		FROM document_request_events e
		JOIN users u ON u.id = e.actor_id
		WHERE e.document_request_id = $1
		ORDER BY e.created_at, e.id`, requestID)
	if err != nil {
		return nil, fmt.Errorf("list history of request %d: %w", requestID, err)
	}
	events, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) {
		var e Event
		err := row.Scan(&e.ID, &e.Actor.ID, &e.Actor.FullName, &e.Actor.Role,
			&e.FromStatus, &e.ToStatus, &e.Reason, &e.CreatedAt)
		return e, err
	})
	if err != nil {
		return nil, fmt.Errorf("list history of request %d: %w", requestID, err)
	}
	return events, nil
}

func (s *Store) revisions(ctx context.Context, requestID int64) ([]Revision, error) {
	rows, err := s.db.Query(ctx, `
		SELECT r.revision_number, r.purpose, r.submitted_at, r.fields,
			coalesce((SELECT jsonb_agg(jsonb_build_object(
				'public_id', a.public_id, 'original_name', a.original_name, 'mime_type', a.mime_type,
				'size_bytes', octet_length(a.content), 'uploaded_at', a.uploaded_at) ORDER BY a.id)
				FROM request_attachments a WHERE a.revision_id = r.id), '[]'::jsonb)
		FROM request_revisions r WHERE r.document_request_id = $1 ORDER BY r.revision_number`, requestID)
	if err != nil {
		return nil, fmt.Errorf("list revisions of request %d: %w", requestID, err)
	}
	revisions, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Revision])
	if err != nil {
		return nil, fmt.Errorf("list revisions of request %d: %w", requestID, err)
	}
	return revisions, nil
}

func (s *Store) insertRequest(ctx context.Context, tx pgx.Tx, studentID int64, in SubmitInput, digest []byte) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `
		INSERT INTO document_requests (student_id, request_type, purpose, idempotency_key, submission_hash)
		VALUES ($1, $2, $3, nullif($4, ''), $5)
		RETURNING id`, studentID, in.RequestType, in.Purpose, in.IdempotencyKey, digest).Scan(&id)
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && constraint.ConstraintName == "document_requests_active_type_check" {
		return 0, &ValidationError{Message: "request_type_code must be active"}
	}
	if err != nil {
		return 0, fmt.Errorf("insert request: %w", err)
	}
	return id, nil
}

func (s *Store) insertRevision(ctx context.Context, tx pgx.Tx, requestID int64, number int, purpose string,
	fields map[string]string, attachments []AttachmentInput) error {
	var revisionID int64
	err := tx.QueryRow(ctx, `
		INSERT INTO request_revisions (document_request_id, revision_number, purpose, fields)
		VALUES ($1, $2, $3, coalesce(nullif($4::jsonb, 'null'::jsonb), '{}'::jsonb)) RETURNING id`, requestID, number, purpose, fields).Scan(&revisionID)
	if err != nil {
		return fmt.Errorf("insert revision %d of request %d: %w", number, requestID, err)
	}
	for _, a := range attachments {
		if _, err := tx.Exec(ctx, `
			INSERT INTO request_attachments (revision_id, original_name, mime_type, content)
			VALUES ($1, $2, $3, $4)`, revisionID, a.OriginalName, a.MIMEType, a.Content); err != nil {
			return fmt.Errorf("insert attachment for revision %d: %w", revisionID, err)
		}
	}
	return nil
}

func (s *Store) attachment(ctx context.Context, requestID, studentID int64, publicID string) (AttachmentInput, error) {
	var a AttachmentInput
	err := s.db.QueryRow(ctx, `
		SELECT a.original_name, a.mime_type, a.content
		FROM request_attachments a
		JOIN request_revisions v ON v.id = a.revision_id
		JOIN document_requests r ON r.id = v.document_request_id
		WHERE a.public_id = $1::text::uuid AND r.id = $2 AND ($3::bigint = 0 OR r.student_id = $3)`,
		publicID, requestID, studentID).Scan(&a.OriginalName, &a.MIMEType, &a.Content)
	return a, err
}

func (s *Store) insertEvent(ctx context.Context, tx pgx.Tx, requestID, actorID int64, from *Status, to Status, reason *string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO document_request_events (document_request_id, actor_id, from_status, to_status, comment)
		VALUES ($1, $2, $3, $4, $5)`, requestID, actorID, from, to, reason)
	if err != nil {
		return fmt.Errorf("insert event for request %d: %w", requestID, err)
	}
	return nil
}

type lockedRequest struct {
	studentID   int64
	status      Status
	version     int64
	requestType RequestType
}

// lockRequest locks the request row for the rest of the transaction.
func (s *Store) lockRequest(ctx context.Context, tx pgx.Tx, id int64) (lockedRequest, error) {
	var r lockedRequest
	err := tx.QueryRow(ctx, "SELECT student_id, status, version, request_type FROM document_requests WHERE id = $1 FOR UPDATE", id).
		Scan(&r.studentID, &r.status, &r.version, &r.requestType)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrRequestNotFound
	}
	if err != nil {
		return r, fmt.Errorf("lock request %d: %w", id, err)
	}
	return r, nil
}

func (s *Store) updateStatus(ctx context.Context, tx pgx.Tx, id int64, status Status, pickup *string) error {
	_, err := tx.Exec(ctx, "UPDATE document_requests SET status = $2, pickup_date=coalesce($3::text::date,pickup_date), version = version + 1 WHERE id = $1", id, status, pickup)
	if err != nil {
		return fmt.Errorf("update request %d: %w", id, err)
	}
	return nil
}

// revise stores the student's new purpose as the next revision and returns
// the request to SUBMITTED.
func (s *Store) revise(ctx context.Context, tx pgx.Tx, id int64, in ReviseInput) error {
	var number int
	err := tx.QueryRow(ctx, `
		SELECT coalesce(max(revision_number), 0) + 1 FROM request_revisions WHERE document_request_id = $1`, id).
		Scan(&number)
	if err != nil {
		return fmt.Errorf("number revision of request %d: %w", id, err)
	}
	if err := s.insertRevision(ctx, tx, id, number, in.Purpose, in.Fields, in.Attachments); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE document_requests SET purpose = $2, status = $3, version = version + 1 WHERE id = $1`,
		id, in.Purpose, StatusSubmitted)
	if err != nil {
		return fmt.Errorf("revise request %d: %w", id, err)
	}
	return nil
}
