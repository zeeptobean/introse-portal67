package academics

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
)

const (
	sheetDraft     = "DRAFT"
	sheetSubmitted = "SUBMITTED"
	sheetFinalized = "FINALIZED"
)

var (
	ErrGradeSheetNotFound  = errors.New("section grade sheet not found")
	ErrGradeSheetConflict  = errors.New("grade sheet has changed or is not editable")
	ErrGradeSheetFinalized = errors.New("finalized grades cannot be directly edited; submit a grade correction")
	ErrGradeSheetManaged   = errors.New("save component scores through the section grade sheet")
	ErrPrimaryOnly         = errors.New("only the designated primary lecturer can submit this grade sheet")
)

type GradeComponent struct {
	Name   string `json:"name"`
	Weight int32  `json:"weight_basis_points"`
}

type ComponentScore struct {
	EnrollmentID int64   `json:"enrollment_id,string"`
	Component    string  `json:"component"`
	Score        float64 `json:"score"`
}

type ReviewStudent struct {
	EnrollmentID    int64   `json:"enrollment_id,string"`
	FullName        string  `json:"full_name"`
	InstitutionalID *string `json:"institutional_id"`
}

type ReviewBand struct {
	Minimum float64 `json:"minimum"`
	Letter  string  `json:"letter"`
	Points  float64 `json:"points"`
}

type GradeSheet struct {
	Students     []ReviewStudent `json:"students,omitempty"`
	Bands        []ReviewBand    `json:"bands,omitempty"`
	ReturnReason *string         `json:"return_reason,omitempty"`
	totalOnly    bool
	SectionID    int64            `json:"section_id,string"`
	Status       string           `json:"status"`
	Version      int64            `json:"version"`
	Components   []GradeComponent `json:"components"`
	Scores       []ComponentScore `json:"scores"`
}

func (s *Store) gradeSheet(ctx context.Context, tx pgx.Tx, sectionID int64, lock bool) (GradeSheet, error) {
	sheet := GradeSheet{SectionID: sectionID}
	query := "SELECT status, version, total_only FROM grade_sheets WHERE section_id = $1"
	if lock {
		query += " FOR UPDATE"
	}
	err := tx.QueryRow(ctx, query, sectionID).Scan(&sheet.Status, &sheet.Version, &sheet.totalOnly)
	if errors.Is(err, pgx.ErrNoRows) {
		return sheet, ErrGradeSheetNotFound
	}
	return sheet, err
}

func (s *Service) GradeSheet(ctx context.Context, viewerID, sectionID int64, staff bool) (GradeSheet, error) {
	var sheet GradeSheet
	err := pgx.BeginTxFunc(ctx, s.store.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if !staff {
			var role *TeachingRole
			err := tx.QueryRow(ctx, "SELECT "+teachingRoleQuery+" FROM sections s WHERE s.id = $1",
				sectionID, viewerID).Scan(&role)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSectionNotFound
			}
			if err != nil {
				return err
			}
			if role == nil {
				return ErrNotAssigned
			}
		}
		var err error
		sheet, err = s.store.gradeSheet(ctx, tx, sectionID, false)
		if err != nil {
			return err
		}
		if sheet.Status == sheetDraft {
			if err := tx.QueryRow(ctx, `SELECT (SELECT reason FROM grade_sheet_events WHERE section_id=$1 AND status='DRAFT' ORDER BY version DESC LIMIT 1)`, sectionID).Scan(&sheet.ReturnReason); err != nil {
				return err
			}
		}
		rows, err := tx.Query(ctx, "SELECT name, weight_basis_points FROM grade_components WHERE section_id = $1 ORDER BY name", sectionID)
		if err != nil {
			return err
		}
		sheet.Components, err = pgx.AppendRows([]GradeComponent{}, rows, pgx.RowToStructByPos[GradeComponent])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `
			SELECT g.enrollment_id, g.component_name, g.score::float8
			FROM component_grades g JOIN enrollments e ON e.id = g.enrollment_id AND e.version = g.enrollment_version
			WHERE g.section_id = $1 AND e.status = 'enrolled' ORDER BY g.enrollment_id, g.component_name`, sectionID)
		if err != nil {
			return err
		}
		sheet.Scores, err = pgx.AppendRows([]ComponentScore{}, rows, pgx.RowToStructByPos[ComponentScore])
		if err != nil || !staff || sheet.Status != sheetSubmitted {
			return err
		}
		// Keep names and grading bands in the same snapshot as the submitted scores.
		rows, err = tx.Query(ctx, `
    SELECT e.id, u.full_name, u.institutional_id FROM enrollments e
    JOIN users u ON u.id = e.student_id
    WHERE e.section_id = $1 AND e.status = 'enrolled' ORDER BY e.id`, sectionID)
		if err != nil {
			return err
		}
		sheet.Students, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ReviewStudent])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `
    SELECT b.lower_bound::float8, b.letter_grade, b.grade_points::float8
    FROM sections s JOIN terms t ON t.id = s.term_id
    JOIN grade_bands b ON b.grading_scale_id = t.grading_scale_id
    WHERE s.id = $1 ORDER BY b.lower_bound DESC`, sectionID)
		if err != nil {
			return err
		}
		sheet.Bands, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ReviewBand])
		return err
	})
	return sheet, err
}

type ComponentResult struct {
	Name           string     `json:"name"`
	Weight         int32      `json:"weight_basis_points"`
	Score          float64    `json:"score"`
	AppealClosesAt *time.Time `json:"appeal_closes_at"`
}

func (s *Service) FinalizedComponents(ctx context.Context, studentID, sectionID int64) ([]ComponentResult, error) {
	rows, err := s.store.db.Query(ctx, `
		SELECT c.name, c.weight_basis_points, g.score::float8, w.closes_at
		FROM grade_sheets sh JOIN grade_components c ON c.section_id = sh.section_id
		JOIN component_grades g ON g.section_id = c.section_id AND g.component_name = c.name
		JOIN enrollments e ON e.id = g.enrollment_id AND e.version = g.enrollment_version
		JOIN sections sec ON sec.id = sh.section_id
        LEFT JOIN appeal_windows w ON w.term_id = sec.term_id AND w.status = 'OPEN'
            AND w.opens_at <= $3 AND $3 < w.closes_at
        WHERE sh.section_id = $1 AND sh.status = 'FINALIZED' AND e.student_id = $2 AND e.status = 'enrolled'
		ORDER BY c.name`, sectionID, studentID, s.now())
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]ComponentResult{}, rows, pgx.RowToStructByPos[ComponentResult])
}

func (s *Store) lockGradeSection(ctx context.Context, tx pgx.Tx, sectionID int64) error {
	var id int64
	err := tx.QueryRow(ctx, "SELECT id FROM sections WHERE id = $1 FOR UPDATE", sectionID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSectionNotFound
	}
	return err
}

func (s *Service) SetGradeRubric(ctx context.Context, sectionID, version int64, components []GradeComponent) (int64, error) {
	nextVersion := version + 1
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.store.lockGradeSection(ctx, tx, sectionID); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		switch {
		case errors.Is(err, ErrGradeSheetNotFound):
			if version != 0 {
				return ErrGradeSheetConflict
			}
			var hasLegacyGrades bool
			if err := tx.QueryRow(ctx, `
				SELECT EXISTS (SELECT 1 FROM grades g JOIN enrollments e ON e.id = g.enrollment_id WHERE e.section_id = $1)`,
				sectionID).Scan(&hasLegacyGrades); err != nil {
				return err
			}
			if hasLegacyGrades {
				return &GradeInputError{Message: "a section with legacy total scores cannot be converted to a component sheet"}
			}
			if _, err := tx.Exec(ctx, "INSERT INTO grade_sheets (section_id) VALUES ($1)", sectionID); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := editableSheet(sheet, version); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "UPDATE grade_sheets SET version = $2, total_only = false WHERE section_id = $1", sectionID, nextVersion); err != nil {
				return err
			}
		}
		names := make([]string, len(components))
		weights := make([]int32, len(components))
		for i, component := range components {
			names[i], weights[i] = component.Name, component.Weight
		}
		var scoredRemoval bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM component_grades WHERE section_id = $1 AND component_name <> ALL($2))`,
			sectionID, names).Scan(&scoredRemoval); err != nil {
			return err
		}
		if scoredRemoval {
			return &GradeInputError{Message: "the rubric cannot remove a component with recorded scores"}
		}
		if _, err := tx.Exec(ctx, "DELETE FROM grade_components WHERE section_id = $1 AND name <> ALL($2)", sectionID, names); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO grade_components (section_id, name, weight_basis_points)
			SELECT $1, c.name, c.weight FROM unnest($2::text[], $3::integer[]) AS c(name, weight)
			ON CONFLICT (section_id, name) DO UPDATE SET weight_basis_points = excluded.weight_basis_points`, sectionID, names, weights)
		return err
	})
	return nextVersion, err
}

func editableSheet(sheet GradeSheet, version int64) error {
	if sheet.Status == sheetFinalized {
		return ErrGradeSheetFinalized
	}
	if sheet.Status != sheetDraft || sheet.Version != version {
		return ErrGradeSheetConflict
	}
	return nil
}

func (s *Service) lockTeacherSection(ctx context.Context, tx pgx.Tx, sectionID, lecturerID int64, primary bool) error {
	role, closes, err := s.store.lockSectionShared(ctx, tx, sectionID, lecturerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSectionNotFound
	}
	if err != nil {
		return err
	}
	if role == nil {
		return ErrNotAssigned
	}
	if primary && *role != TeachingPrimary {
		return ErrPrimaryOnly
	}
	if !s.now().Before(closes) {
		return ErrGradingClosed
	}
	return nil
}

func (s *Service) SaveComponentScores(ctx context.Context, lecturerID, sectionID, version int64, scores []ComponentScore) (int64, error) {
	var changed bool
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.lockTeacherSection(ctx, tx, sectionID, lecturerID, false); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		if err != nil {
			return err
		}
		if err := editableSheet(sheet, version); err != nil {
			return err
		}
		changed, err = saveDraftScores(ctx, tx, sectionID, lecturerID, scores)
		return err
	})
	if changed && err == nil {
		version++
	}
	return version, err
}

// The caller locks the editable sheet. Distinguish an unchanged cell from
// an invalid enrollment so retries leave both the audit and version intact.
func saveDraftScores(ctx context.Context, tx pgx.Tx, sectionID, lecturerID int64, scores []ComponentScore) (bool, error) {
	changed := false
	for _, score := range scores {
		if err := validateScore(score.Score); err != nil {
			return false, &GradeInputError{Message: err.Error()}
		}
		var valid, saved bool
		err := tx.QueryRow(ctx, `
			WITH cell AS (
				SELECT c.section_id, e.id, e.version, c.name FROM enrollments e
				JOIN grade_components c ON c.section_id = e.section_id AND c.name = $3
				WHERE e.section_id = $1 AND e.id = $2 AND e.status = 'enrolled' FOR UPDATE OF e
			), saved AS (
				INSERT INTO component_grades (section_id, enrollment_id, enrollment_version, component_name, score, graded_by)
				SELECT section_id, id, version, name, $4, $5 FROM cell
				ON CONFLICT (enrollment_id, component_name) DO UPDATE SET
					score = excluded.score, graded_by = excluded.graded_by, graded_at = now(),
					enrollment_version = excluded.enrollment_version
				WHERE component_grades.score <> excluded.score
					OR component_grades.enrollment_version <> excluded.enrollment_version
				RETURNING 1
			) SELECT EXISTS (SELECT FROM cell), EXISTS (SELECT FROM saved)`,
			sectionID, score.EnrollmentID, score.Component, score.Score, lecturerID).Scan(&valid, &saved)
		if err != nil {
			return false, err
		}
		if !valid {
			return false, &GradeInputError{Message: fmt.Sprintf("enrollment %d or grade component is invalid for this section", score.EnrollmentID)}
		}
		changed = changed || saved
	}
	if changed {
		_, err := tx.Exec(ctx, "UPDATE grade_sheets SET version = version + 1 WHERE section_id = $1", sectionID)
		return true, err
	}
	return false, nil
}

func (s *Service) SubmitGradeSheet(ctx context.Context, lecturerID, sectionID, version int64) (int64, error) {
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.lockTeacherSection(ctx, tx, sectionID, lecturerID, true); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		if err != nil {
			return err
		}
		if err := editableSheet(sheet, version); err != nil {
			return err
		}
		if err := checkGradeSheetComplete(ctx, tx, sectionID); err != nil {
			return err
		}
		return transitionGradeSheet(ctx, tx, sectionID, version+1, lecturerID, sheetSubmitted, "", "submitted")
	})
	return version + 1, err
}

func checkGradeSheetComplete(ctx context.Context, tx pgx.Tx, sectionID int64) error {
	// A roster projection can change a student's enrollment version during
	// review. Keep the checked attempts stable through publication, including
	// cancelled rows that could be reactivated by a delayed add.
	if _, err := tx.Exec(ctx, "SELECT id FROM enrollments WHERE section_id = $1 ORDER BY id FOR SHARE", sectionID); err != nil {
		return err
	}
	var weight int
	var missing bool
	err := tx.QueryRow(ctx, `
		SELECT coalesce((SELECT sum(weight_basis_points) FROM grade_components WHERE section_id = $1), 0),
			EXISTS (SELECT 1 FROM enrollments e JOIN grade_components c ON c.section_id = e.section_id
				LEFT JOIN component_grades g ON g.enrollment_id = e.id AND g.enrollment_version = e.version AND g.component_name = c.name
				WHERE e.section_id = $1 AND e.status = 'enrolled' AND g.enrollment_id IS NULL)`, sectionID).
		Scan(&weight, &missing)
	if err != nil {
		return err
	}
	if weight != 10000 {
		return &GradeInputError{Message: "component weights must sum to 10000 basis points"}
	}
	if missing {
		return &GradeInputError{Message: "all active enrollments need a score in every component"}
	}
	return nil
}

func (s *Service) ReviewGradeSheet(ctx context.Context, reviewerID, sectionID, version int64, finalize bool, reason string) (int64, error) {
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.store.lockGradeSection(ctx, tx, sectionID); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		if err != nil {
			return err
		}
		if sheet.Status != sheetSubmitted || sheet.Version != version {
			return ErrGradeSheetConflict
		}
		if !finalize {
			return transitionGradeSheet(ctx, tx, sectionID, version+1, reviewerID, sheetDraft, reason, "returned")
		}
		if err := checkGradeSheetComplete(ctx, tx, sectionID); err != nil {
			return err
		}
		if err := s.store.saveOfficialTotals(ctx, tx, sectionID, nil, reviewerID); err != nil {
			return err
		}
		return transitionGradeSheet(ctx, tx, sectionID, version+1, reviewerID, sheetFinalized, reason, "finalized")
	})
	return version + 1, err
}

func (s *Store) saveOfficialTotals(ctx context.Context, tx pgx.Tx, sectionID int64, enrollmentID *int64, actorID int64) error {
	rows, err := tx.Query(ctx, `
		SELECT e.id, round(sum(g.score * c.weight_basis_points) / 10000, 1)::float8
		FROM enrollments e JOIN component_grades g ON g.enrollment_id = e.id AND g.enrollment_version = e.version
		JOIN grade_components c ON c.section_id = g.section_id AND c.name = g.component_name
		WHERE e.section_id = $1 AND e.status = 'enrolled' AND ($2::bigint IS NULL OR e.id = $2)
		GROUP BY e.id ORDER BY e.id`, sectionID, enrollmentID)
	if err != nil {
		return err
	}
	totals, err := pgx.CollectRows(rows, pgx.RowToStructByPos[GradeInput])
	if err != nil {
		return err
	}
	source := "FINALIZATION"
	if enrollmentID != nil {
		source = "CORRECTION"
	}
	for _, total := range totals {
		if err := s.saveGrade(ctx, tx, total.EnrollmentID, actorID, total.Score, source); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) CorrectGrade(ctx context.Context, reviewerID, sectionID, version int64, change ComponentScore, reason string, appealPublicID *string) (int64, error) {
	if err := validateScore(change.Score); err != nil {
		return 0, &GradeInputError{Message: err.Error()}
	}
	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.store.lockGradeSection(ctx, tx, sectionID); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		if err != nil {
			return err
		}
		if sheet.Status != sheetFinalized || sheet.Version != version {
			return ErrGradeSheetConflict
		}
		var appealID *int64
		var appealVersion int64
		if appealPublicID != nil {
			err := tx.QueryRow(ctx, `
				SELECT id, version FROM grade_appeals WHERE public_id = $1::text::uuid AND enrollment_id = $2
					AND component_name = $3 AND status = 'APPROVED' FOR UPDATE`,
				appealPublicID, change.EnrollmentID, change.Component).Scan(&appealID, &appealVersion)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrAppealConflict
			}
			if err != nil {
				return err
			}
		}
		var previous float64
		err = tx.QueryRow(ctx, `
			SELECT g.score::float8 FROM component_grades g JOIN enrollments e ON e.id = g.enrollment_id AND e.version = g.enrollment_version
			WHERE g.section_id = $1 AND g.enrollment_id = $2 AND g.component_name = $3 AND e.status = 'enrolled'
			FOR UPDATE OF g FOR SHARE OF e`, sectionID, change.EnrollmentID, change.Component).Scan(&previous)
		if errors.Is(err, pgx.ErrNoRows) {
			return &GradeInputError{Message: "no active component score to correct"}
		}
		if err != nil {
			return err
		}
		if previous == change.Score {
			return &GradeInputError{Message: "the corrected score must differ from the current score"}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO grade_corrections (section_id, enrollment_id, component_name, old_score, new_score, reason, approved_by, appeal_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			sectionID, change.EnrollmentID, change.Component, previous, change.Score, reason, reviewerID, appealID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE component_grades SET score = $4, graded_by = $5, graded_at = now()
			WHERE section_id = $1 AND enrollment_id = $2 AND component_name = $3`,
			sectionID, change.EnrollmentID, change.Component, change.Score, reviewerID); err != nil {
			return err
		}
		if err := s.store.saveOfficialTotals(ctx, tx, sectionID, &change.EnrollmentID, reviewerID); err != nil {
			return err
		}
		if appealID != nil {
			if err := transitionAppeal(ctx, tx, *appealID, appealVersion+1, reviewerID, "COMPLETED", reason); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE grade_sheets SET version = version + 1 WHERE section_id = $1", sectionID)
		return err
	})
	return version + 1, err
}

func transitionGradeSheet(ctx context.Context, tx pgx.Tx, sectionID, version, actorID int64, status, reason, event string) error {
	if _, err := tx.Exec(ctx, "UPDATE grade_sheets SET status = $2, version = $3 WHERE section_id = $1",
		sectionID, status, version); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO grade_sheet_events (section_id, status, version, actor_id, reason)
		VALUES ($1, $2, $3, $4, nullif($5, ''))`, sectionID, status, version, actorID, reason); err != nil {
		return err
	}
	// Capture recipients in the publication transaction. A later roster change
	// must not redirect a notification to a different enrollment.
	var data []byte
	err := tx.QueryRow(ctx, `
		SELECT jsonb_build_object('section_id',s.id,'status',$2::text,'course_code',c.code)
		    || CASE $3::text
		        WHEN 'returned' THEN jsonb_build_object('lecturer_id',s.lecturer_id)
		        WHEN 'finalized' THEN jsonb_build_object('student_ids',ARRAY(
		            SELECT student_id FROM enrollments WHERE section_id=s.id AND status='enrolled' ORDER BY student_id))
		        ELSE '{}'::jsonb END
		FROM sections s JOIN courses c ON c.id=s.course_id WHERE s.id=$1`, sectionID, status, event).Scan(&data)
	if err != nil {
		return err
	}
	return events.Add(ctx, tx, "grades", events.Event{
		Type: "grades.grade_sheet." + event, SchemaVersion: 1, Producer: "grades-service", OccurredAt: time.Now().UTC(),
		Aggregate: events.Aggregate{Type: "grade_sheet", ID: strconv.FormatInt(sectionID, 10), Version: version},
		ActorID:   actorID, Data: data,
	})
}

type SubmittedSheet struct {
	SectionID       int64     `json:"section_id,string"`
	SectionCode     string    `json:"section_code"`
	CourseCode      string    `json:"course_code"`
	TermID          int64     `json:"term_id,string"`
	PrimaryLecturer string    `json:"primary_lecturer"`
	StudentCount    int       `json:"student_count"`
	SubmittedAt     time.Time `json:"submitted_at"`
	Version         int64     `json:"version"`
}

func (s *Store) submittedSheets(ctx context.Context, termID *int64) ([]SubmittedSheet, error) {
	rows, err := s.db.Query(ctx, `
 SELECT s.id,s.section_code,c.code,s.term_id,u.full_name,
 (SELECT count(*) FROM enrollments r WHERE r.section_id=s.id AND r.status='enrolled'), e.created_at,h.version
 FROM grade_sheets h JOIN grade_sheet_events e ON e.section_id=h.section_id AND e.version=h.version
 JOIN sections s ON s.id=h.section_id JOIN courses c ON c.id=s.course_id JOIN users u ON u.id=s.lecturer_id
 WHERE h.status='SUBMITTED' AND ($1::bigint IS NULL OR s.term_id=$1)
 ORDER BY e.created_at,s.id`, termID)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]SubmittedSheet{}, rows, pgx.RowToStructByPos[SubmittedSheet])
}
