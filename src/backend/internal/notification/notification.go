package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
)

type Item struct {
	EventID    string     `json:"event_id"`
	Kind       string     `json:"kind"`
	SubjectID  string     `json:"subject_id"`
	Message    string     `json:"message"`
	OccurredAt time.Time  `json:"occurred_at"`
	ReadAt     *time.Time `json:"read_at"`
}

func Handler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _ := auth.UserFromContext(r.Context())
		ctx := r.Context()
		rows, err := pool.Query(ctx, `
			SELECT event_id::text, kind, subject_id, message, occurred_at, read_at
			FROM notifications WHERE recipient_id = $1
			ORDER BY occurred_at DESC, event_id DESC LIMIT 50`, user.ID)
		if err != nil {
			slog.ErrorContext(ctx, "list notifications", "error", err)
			httpx.InternalError(w)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
		if err != nil {
			slog.ErrorContext(ctx, "decode notifications", "error", err)
			httpx.InternalError(w)
			return
		}
		if items == nil {
			items = []Item{}
		}
		httpx.WriteJSON(w, http.StatusOK, items)
	}
}

func MarkRead(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			httpx.BadRequest(w, "invalid notification id")
			return
		}
		user, _ := auth.UserFromContext(r.Context())
		var item Item
		err = pool.QueryRow(r.Context(), `
			UPDATE notifications SET read_at = coalesce(read_at, now())
			WHERE event_id = $1::text::uuid AND recipient_id = $2
			RETURNING event_id::text, kind, subject_id, message, occurred_at, read_at`, id.String(), user.ID).
			Scan(&item.EventID, &item.Kind, &item.SubjectID, &item.Message, &item.OccurredAt, &item.ReadAt)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, http.StatusNotFound, "notification not found")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "mark notification read", "error", err)
			httpx.InternalError(w)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, item)
	}
}

type template struct {
	message string
	staff   bool
}

var templates = map[string]template{
	"registration.enrollment.created":         {"You registered for a section.", false},
	"registration.enrollment.cancelled":       {"You cancelled a section registration.", false},
	"academic.grade.recorded":                 {"A lecturer recorded or updated a grade.", false}, // before the grades split
	"academic.grade.orphaned":                 {"A grade needs review after an enrollment was cancelled.", true},
	"grades.grade.recorded":                   {"A lecturer recorded or updated a grade.", false},
	"grades.grade.orphaned":                   {"A grade needs review after an enrollment was cancelled.", true},
	"affairs.document_request.submitted":      {"A student request is ready for review.", true},
	"affairs.document_request.decided":        {"Staff reviewed your request.", false}, // before the PA3 workflow
	"affairs.document_request.status_changed": {"Your request has a new status.", false},
	"affairs.tuition.charge.added":            {"Staff added a tuition charge.", false},
	"affairs.tuition.payment.recorded":        {"Staff recorded a simulated tuition payment.", false},
	"affairs.tuition.payment.updated":         {"Staff updated a simulated tuition payment.", false},
	"affairs.tuition.payment.voided":          {"Staff voided a simulated tuition payment.", false},
}

func Project(ctx context.Context, tx pgx.Tx, event events.Event) error {
	switch event.Type {
	case "registration.window.opened", "grades.grade_sheet.submitted", "grades.grade_sheet.returned", "grades.grade_sheet.finalized":
		return projectLifecycle(ctx, tx, event)
	}
	template, ok := templates[event.Type]
	if !ok {
		return nil
	}
	if event.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema version for %s", event.Type)
	}
	if template.staff {
		_, err := tx.Exec(ctx, `
			INSERT INTO notifications (event_id, recipient_id, kind, subject_id, message, occurred_at)
			SELECT $1, id, $2, $3, $4, $5 FROM users WHERE role = 'AFFAIRS_STAFF' AND is_active
			ON CONFLICT DO NOTHING`, event.ID.String(), event.Type, event.Aggregate.ID, template.message, event.OccurredAt)
		return err
	}
	var data struct {
		StudentID   int64  `json:"student_id"`
		GradeSource string `json:"grade_source"`
	}
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	if event.Type == "grades.grade.recorded" {
		switch data.GradeSource {
		case "FINALIZATION":
			return nil // the sheet event names the course and full recipient list
		case "CORRECTION":
			template.message = "Your official grade has been corrected."
		}
	}
	if data.StudentID <= 0 {
		return fmt.Errorf("%s is missing student_id", event.Type)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO notifications (event_id, recipient_id, kind, subject_id, message, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING`, event.ID.String(), data.StudentID, event.Type, event.Aggregate.ID, template.message, event.OccurredAt)
	return err
}

func projectLifecycle(ctx context.Context, tx pgx.Tx, event events.Event) error {
	if event.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema version for %s", event.Type)
	}
	var data struct {
		Track    string  `json:"program_track"`
		Cohort   int     `json:"cohort_year"`
		Course   string  `json:"course_code"`
		Lecturer int64   `json:"lecturer_id"`
		Students []int64 `json:"student_ids"`
	}
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	// Older sheet events lack a recipient snapshot. Never broadcast on missing IDs.
	var message, role string
	var recipients []int64
	switch event.Type {
	case "registration.window.opened":
		role, message = "STUDENT", "Your course registration window is open."
	case "grades.grade_sheet.submitted":
		role, message = "ACADEMIC_STAFF", "A grade sheet is ready for review."
	case "grades.grade_sheet.returned":
		role, message = "LECTURER", "Your grade sheet was returned. Review the staff comment."
		recipients = []int64{data.Lecturer}
	case "grades.grade_sheet.finalized":
		role, message = "STUDENT", "Your official grade has been published."
		recipients = data.Students
	}
	if data.Course != "" {
		message = data.Course + ": " + message
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO notifications(event_id,recipient_id,kind,subject_id,message,occurred_at)
		SELECT $1,id,$2,$3,$4,$5 FROM users
		WHERE is_active AND role=$6 AND CASE $2::text
		    WHEN 'registration.window.opened' THEN program_track=$7 AND cohort_year=$8
		    WHEN 'grades.grade_sheet.submitted' THEN true
		    ELSE id=ANY($9::bigint[]) END
		ON CONFLICT DO NOTHING`, event.ID.String(), event.Type, event.Aggregate.ID, message, event.OccurredAt,
		role, data.Track, data.Cohort, recipients)
	return err
}
