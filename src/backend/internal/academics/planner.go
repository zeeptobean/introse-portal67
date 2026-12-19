package academics

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

var errPlannerSections = errors.New("each section must belong to the term and be visible in the student's catalog")

type PlannerDraft struct {
	PublicID   string    `json:"public_id"`
	TermID     int64     `json:"term_id,string"`
	Name       string    `json:"name"`
	SectionIDs []string  `json:"section_ids"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (s *Store) savePlannerDraft(ctx context.Context, studentID int64, draft PlannerDraft, sections []int64) (PlannerDraft, error) {
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		role, active, err := s.lockUser(ctx, tx, studentID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (role != "STUDENT" || !active)) {
			return ErrNotStudent
		}
		if err != nil {
			return err
		}
		var id int64
		err = tx.QueryRow(ctx, `
			INSERT INTO planner_drafts (student_id, term_id, name)
			VALUES ($1, $2, $3) ON CONFLICT (student_id, term_id, name) DO UPDATE SET updated_at = now()
			RETURNING id, public_id::text, updated_at`, studentID, draft.TermID, draft.Name).
			Scan(&id, &draft.PublicID, &draft.UpdatedAt)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM planner_items WHERE planner_id = $1", id); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO planner_items (planner_id, section_id, position)
			SELECT $1, sec.id, choice.position
			FROM unnest($2::bigint[]) WITH ORDINALITY AS choice(id, position)
			JOIN sections sec ON sec.id = choice.id AND sec.term_id = $3
			JOIN users u ON u.id = $4
			WHERE sec.publication_status='PUBLISHED' AND (sec.cohort_year IS NULL OR sec.cohort_year=u.cohort_year) AND (sec.program_track = coalesce(u.program_track, 'STANDARD')
				OR (u.program_track = 'PROJECT_BASED' AND sec.program_track = 'STANDARD' AND sec.is_cross_enrollment_allowed))`,
			id, sections, draft.TermID, studentID)
		if err == nil && tag.RowsAffected() != int64(len(sections)) {
			return errPlannerSections
		}
		return err
	})
	return draft, err
}

func (s *Store) plannerDrafts(ctx context.Context, studentID int64, termID *int64) ([]PlannerDraft, error) {
	rows, err := s.db.Query(ctx, `
		SELECT d.public_id::text, d.term_id, d.name,
			ARRAY(SELECT section_id::text FROM planner_items WHERE planner_id = d.id ORDER BY position), d.updated_at
		FROM planner_drafts d
		WHERE d.student_id = $1 AND ($2::bigint IS NULL OR d.term_id = $2)
		ORDER BY d.updated_at DESC, d.id DESC`, studentID, termID)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]PlannerDraft{}, rows, pgx.RowToStructByPos[PlannerDraft])
}

func (h *Handler) SavePlannerDraft(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TermID     int64    `json:"term_id,string"`
		Name       string   `json:"name"`
		SectionIDs []string `json:"section_ids"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.TermID <= 0 || in.Name == "" || utf8.RuneCountInString(in.Name) > 100 || in.SectionIDs == nil || len(in.SectionIDs) > 50 {
		httpx.BadRequest(w, "term_id, name of 1 to 100 characters and an array of up to 50 section IDs are required")
		return
	}
	sections := make([]int64, 0, len(in.SectionIDs))
	seen := make(map[int64]bool, len(in.SectionIDs))
	for _, raw := range in.SectionIDs {
		id, ok := h.sectionID(w, r, raw)
		if !ok {
			return
		}
		if seen[id] {
			httpx.BadRequest(w, "a section can appear only once")
			return
		}
		seen[id] = true
		sections = append(sections, id)
	}
	for i, id := range sections {
		in.SectionIDs[i] = strconv.FormatInt(id, 10)
	}
	u, _ := auth.UserFromContext(r.Context())
	draft, err := h.service.store.savePlannerDraft(r.Context(), u.ID,
		PlannerDraft{TermID: in.TermID, Name: in.Name, SectionIDs: in.SectionIDs}, sections)
	var constraint *pgconn.PgError
	switch {
	case errors.Is(err, errPlannerSections):
		httpx.BadRequest(w, err.Error())
	case errors.As(err, &constraint) && constraint.ConstraintName == "planner_drafts_term_id_fkey":
		httpx.Error(w, http.StatusNotFound, "term not found")
	case err != nil:
		h.fail(w, r, "save planner draft", err)
	default:
		httpx.WriteJSON(w, http.StatusOK, draft)
	}
}

func (h *Handler) PlannerDrafts(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	drafts, err := h.service.store.plannerDrafts(r.Context(), u.ID, termID)
	if err != nil {
		h.fail(w, r, "list planner drafts", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, drafts)
}
