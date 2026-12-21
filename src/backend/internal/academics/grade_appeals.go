package academics

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

var (
	ErrAppealClosed   = errors.New("the grade appeal window is closed")
	ErrAppealNotFound = errors.New("grade appeal or eligible finalized component not found")
	ErrAppealConflict = errors.New("an appeal is already open or its current state does not permit this change")
)

type AppealWindow struct {
	TermID   int64     `json:"term_id,string"`
	OpensAt  time.Time `json:"opens_at"`
	ClosesAt time.Time `json:"closes_at"`
	Status   string    `json:"status"`
}

type GradeAppeal struct {
	PublicID     string    `json:"public_id"`
	EnrollmentID int64     `json:"enrollment_id,string"`
	Component    string    `json:"component"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"`
	Version      int64     `json:"version"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

const appealColumns = "a.public_id::text, a.enrollment_id, a.component_name, a.reason, a.status, a.version, a.submitted_at"

func (s *Service) submitGradeAppeal(ctx context.Context, studentID, sectionID int64, component, reason string) (GradeAppeal, error) {
	var out GradeAppeal
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		var enrollmentID int64
		var open bool
		err := tx.QueryRow(ctx, `
			SELECT e.id, coalesce(w.status = 'OPEN' AND w.opens_at <= $4 AND $4 < w.closes_at, false)
			FROM enrollments e JOIN sections sec ON sec.id = e.section_id
			JOIN grade_sheets sh ON sh.section_id = sec.id AND sh.status = 'FINALIZED'
			JOIN component_grades g ON g.enrollment_id = e.id AND g.enrollment_version = e.version AND g.component_name = $3
			LEFT JOIN appeal_windows w ON w.term_id = sec.term_id
			WHERE e.student_id = $1 AND e.section_id = $2 AND e.status = 'enrolled'`,
			studentID, sectionID, component, s.now()).Scan(&enrollmentID, &open)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAppealNotFound
		}
		if err != nil {
			return err
		}
		if !open {
			return ErrAppealClosed
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO grade_appeals AS a (enrollment_id, component_name, reason)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING RETURNING `+appealColumns, enrollmentID, component, reason).
			Scan(&out.PublicID, &out.EnrollmentID, &out.Component, &out.Reason, &out.Status, &out.Version, &out.SubmittedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAppealConflict
		}
		return err
	})
	return out, err
}

func (s *Store) listGradeAppeals(ctx context.Context, studentID int64) ([]GradeAppeal, error) {
	rows, err := s.db.Query(ctx, "SELECT "+appealColumns+`
		FROM grade_appeals a JOIN enrollments e ON e.id = a.enrollment_id
		WHERE ($1::bigint = 0 OR e.student_id = $1) ORDER BY a.submitted_at DESC, a.id DESC`, studentID)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]GradeAppeal{}, rows, pgx.RowToStructByPos[GradeAppeal])
}

func transitionAppeal(ctx context.Context, tx pgx.Tx, id, version, reviewerID int64, status, reason string) error {
	if _, err := tx.Exec(ctx, "UPDATE grade_appeals SET status = $2, version = $3 WHERE id = $1", id, status, version); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO grade_appeal_events (appeal_id, version, status, actor_id, reason) VALUES ($1, $2, $3, $4, $5)`,
		id, version, status, reviewerID, reason)
	return err
}

func (s *Store) reviewGradeAppeal(ctx context.Context, publicID string, version, reviewerID int64, target, reason string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		var id, currentVersion int64
		var status string
		err := tx.QueryRow(ctx, "SELECT id, version, status FROM grade_appeals WHERE public_id = $1::text::uuid FOR UPDATE",
			publicID).Scan(&id, &currentVersion, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAppealNotFound
		}
		if err != nil {
			return err
		}
		valid := (status == "SUBMITTED" && target == "UNDER_REVIEW") ||
			(status == "UNDER_REVIEW" && (target == "APPROVED" || target == "REJECTED"))
		if currentVersion != version || !valid {
			return ErrAppealConflict
		}
		return transitionAppeal(ctx, tx, id, version+1, reviewerID, target, reason)
	})
}

func (h *Handler) SetAppealWindow(w http.ResponseWriter, r *http.Request) {
	var in AppealWindow
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.TermID <= 0 || in.OpensAt.IsZero() ||
		!in.OpensAt.Before(in.ClosesAt) || (in.Status != "OPEN" && in.Status != "CLOSED") {
		httpx.BadRequest(w, "term_id, valid time bounds and OPEN or CLOSED status are required")
		return
	}
	_, err := h.service.store.db.Exec(r.Context(), `
		INSERT INTO appeal_windows (term_id, opens_at, closes_at, status) VALUES ($1, $2, $3, $4)
		ON CONFLICT (term_id) DO UPDATE SET opens_at = excluded.opens_at, closes_at = excluded.closes_at, status = excluded.status`,
		in.TermID, in.OpensAt, in.ClosesAt, in.Status)
	if err != nil {
		var constraint *pgconn.PgError
		if errors.As(err, &constraint) && constraint.Code == "23503" {
			httpx.Error(w, http.StatusNotFound, "term not found")
			return
		}
		h.fail(w, r, "save appeal window", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, in)
}

func (h *Handler) SubmitGradeAppeal(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		Component string `json:"component"`
		Reason    string `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	in.Component, in.Reason = strings.TrimSpace(in.Component), strings.TrimSpace(in.Reason)
	if in.Component == "" || in.Reason == "" || utf8.RuneCountInString(in.Reason) > 1000 {
		httpx.BadRequest(w, "component and a reason of 1 to 1000 characters are required")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	appeal, err := h.service.submitGradeAppeal(r.Context(), u.ID, id, in.Component, in.Reason)
	if err != nil {
		h.fail(w, r, "submit grade appeal", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, appeal)
}

func (h *Handler) GradeAppeals(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var studentID int64
	if u.Role == auth.RoleStudent {
		studentID = u.ID
	}
	appeals, err := h.service.store.listGradeAppeals(r.Context(), studentID)
	if err != nil {
		h.fail(w, r, "list grade appeals", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, appeals)
}

func (h *Handler) ReviewGradeAppeal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	var in struct {
		gradeSheetUpdate
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version <= 0 {
		httpx.BadRequest(w, "version and a review decision are required")
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Reason == "" || utf8.RuneCountInString(in.Reason) > 1000 {
		httpx.BadRequest(w, "a reason of 1 to 1000 characters is required")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	if err := h.service.store.reviewGradeAppeal(r.Context(), id.String(), in.Version, u.ID, in.Status, in.Reason); err != nil {
		h.fail(w, r, "review grade appeal", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{in.Status, in.Version + 1})
}
