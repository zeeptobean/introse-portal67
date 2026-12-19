package academics

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
)

var (
	ErrCohortRestricted = errors.New("this section is outside the student's cohort")
	ErrTrackRestricted  = errors.New("this section is outside the student's program track")
	ErrPetitionRequired = errors.New("an approved cross-registration petition is required")
	ErrIncompleteBundle = errors.New("this lab course needs both theory and practice schedules")
	ErrPetitionNotFound = errors.New("cross-registration petition not found")
	ErrPetitionReviewed = errors.New("cross-registration petition already reviewed")
)

type RegistrationWindow struct {
	Version      int64     `json:"version"`
	TermID       int64     `json:"term_id,string"`
	Track        string    `json:"program_track"`
	Cohort       int16     `json:"cohort_year"`
	OpensAt      time.Time `json:"opens_at"`
	ClosesAt     time.Time `json:"closes_at"`
	DropDeadline time.Time `json:"drop_deadline"`
	Status       string    `json:"status"`
}

var errWindowConflict = errors.New("stale or invalid registration window transition")

func validWindowChange(old, next string) bool {
	switch old {
	case "", "SCHEDULED", "CLOSED":
		return next == "SCHEDULED" || next == "OPEN" || next == "CLOSED"
	case "OPEN", "SUSPENDED":
		return next == "OPEN" || next == "SUSPENDED" || next == "CLOSED"
	}
	return false
}

func (s *Store) setRegistrationWindow(ctx context.Context, actor int64, w RegistrationWindow) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		var old string
		var version, id int64
		err := tx.QueryRow(ctx, `SELECT status,version FROM registration_windows
 WHERE term_id=$1 AND program_track=$2 AND cohort_year=$3 FOR UPDATE`, w.TermID, w.Track, w.Cohort).Scan(&old, &version)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if version != w.Version || !validWindowChange(old, w.Status) {
			return errWindowConflict
		}
		err = tx.QueryRow(ctx, `
 INSERT INTO registration_windows(term_id,program_track,cohort_year,opens_at,closes_at,drop_deadline,status)
 VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(term_id,program_track,cohort_year) DO UPDATE SET
 opens_at=excluded.opens_at,closes_at=excluded.closes_at,drop_deadline=excluded.drop_deadline,
 status=excluded.status,version=registration_windows.version+1
 WHERE registration_windows.version=$8 RETURNING id,version`,
			w.TermID, w.Track, w.Cohort, w.OpensAt, w.ClosesAt, w.DropDeadline, w.Status, w.Version).Scan(&id, &w.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return errWindowConflict
		}
		if err != nil || w.Status != "OPEN" || old == "OPEN" {
			return err
		}
		data, err := json.Marshal(w)
		if err != nil {
			return err
		}
		return events.Add(ctx, tx, "registration", events.Event{
			Type: "registration.window.opened", SchemaVersion: 1, Producer: "registration-service", OccurredAt: time.Now().UTC(),
			Aggregate: events.Aggregate{Type: "registration_window", ID: strconv.FormatInt(id, 10), Version: w.Version}, ActorID: actor, Data: data})
	})
}

func (s *Store) registrationWindows(ctx context.Context, studentID int64, termID *int64) ([]RegistrationWindow, error) {
	rows, err := s.db.Query(ctx, `
 SELECT version,term_id,program_track,cohort_year,opens_at,closes_at,drop_deadline,status FROM registration_windows w
 WHERE ($1::bigint=0 OR EXISTS(SELECT 1 FROM users u WHERE u.id=$1 AND u.is_active
 AND u.program_track=w.program_track AND u.cohort_year=w.cohort_year))
 AND ($2::bigint IS NULL OR w.term_id=$2) ORDER BY opens_at DESC,id`, studentID, termID)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]RegistrationWindow{}, rows, pgx.RowToStructByPos[RegistrationWindow])
}

func (s *Service) checkRegistrationPolicy(ctx context.Context, tx pgx.Tx, sec lockedSection, c Claim, action string) error {
	var track string
	var approved, cohortAllowed, published bool
	var dropDeadline time.Time
	query := `
		SELECT u.program_track, s.publication_status='PUBLISHED', (s.cohort_year IS NULL OR s.cohort_year IS NOT DISTINCT FROM u.cohort_year), w.opens_at, w.closes_at, w.drop_deadline,
			EXISTS (SELECT 1 FROM cross_registration_petitions p
				WHERE p.student_id = u.id AND p.section_id = $3 AND p.status = 'APPROVED' AND p.reviewed_at <= $4)
		FROM users u JOIN sections s ON s.id=$3 JOIN registration_windows w ON w.term_id = $2
			AND w.program_track = u.program_track AND w.cohort_year = u.cohort_year
		WHERE u.id = $1 AND w.status = 'OPEN'`
	// Previews use a read-only transaction. Serialize actual writes with
	// suspension or closure of this window through the end of the transaction.
	if action != "" {
		query += " FOR SHARE OF w"
	}
	err := tx.QueryRow(ctx, query, c.StudentID, sec.TermID, c.SectionID, c.AcceptedAt).
		Scan(&track, &published, &cohortAllowed, &sec.RegistrationOpensAt, &sec.RegistrationClosesAt, &dropDeadline, &approved)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRegistrationClosed
	}
	if err != nil {
		return err
	}
	if action == ActionDrop {
		sec.RegistrationClosesAt = dropDeadline
	}
	if err := checkRegistrationWindow(sec, c.AcceptedAt); err != nil || action == ActionDrop {
		return err
	}
	if !published {
		return ErrSectionNotFound
	}
	if !cohortAllowed {
		return ErrCohortRestricted
	}
	if sec.ProgramTrack != track {
		if track != "PROJECT_BASED" || sec.ProgramTrack != "STANDARD" || !sec.CrossEnrollment {
			return ErrTrackRestricted
		}
		if !approved {
			return ErrPetitionRequired
		}
	}
	if sec.HasLab {
		var bundled bool
		err := tx.QueryRow(ctx, `
			SELECT count(DISTINCT session_type) = 2 FROM section_schedules
			WHERE section_id = $1 AND session_type IN ('THEORY', 'PRACTICE')`, c.SectionID).Scan(&bundled)
		if err != nil {
			return err
		}
		if !bundled {
			return ErrIncompleteBundle
		}
	}
	return nil
}

type RegistrationPreview struct {
	Eligible  bool       `json:"eligible"`
	Warning   *string    `json:"warning,omitempty"`
	Conflicts []Conflict `json:"conflicts,omitempty"`
}

func (s *Service) PreviewRegistration(ctx context.Context, studentID, sectionID int64) (RegistrationPreview, error) {
	var preview RegistrationPreview
	err := s.store.readOnly(ctx, func(tx pgx.Tx) error {
		sec, err := s.checkClaim(ctx, tx, Claim{StudentID: studentID, SectionID: sectionID, AcceptedAt: s.now()})
		if err != nil {
			return err
		}
		active, err := s.store.countActive(ctx, tx, sectionID)
		if err != nil {
			return err
		}
		if s.seats != nil {
			taken, err := s.seats.Taken(ctx, []int64{sectionID})
			if err != nil {
				return ErrSeatsUnavailable
			}
			active = max(active, taken[sectionID])
		}
		if active >= sec.Capacity {
			return ErrSectionFull
		}
		conflicts, err := s.store.scheduleConflicts(ctx, tx, studentID, sectionID)
		if err != nil {
			return err
		}
		preview = RegistrationPreview{Eligible: true, Conflicts: conflicts}
		if len(conflicts) > 0 {
			preview.Warning = new(WarningConflictDetected)
		}
		return nil
	})
	return preview, err
}

type CrossRegistrationPetition struct {
	StudentID   int64      `json:"student_id,string"`
	SectionID   int64      `json:"section_id,string"`
	Purpose     string     `json:"purpose"`
	Status      string     `json:"status"`
	SubmittedAt time.Time  `json:"submitted_at"`
	ReviewedBy  *int64     `json:"reviewed_by,string,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
}

const petitionColumns = "student_id, section_id, purpose, status, submitted_at, reviewed_by, reviewed_at"

func scanPetition(row pgx.Row) (CrossRegistrationPetition, error) {
	var p CrossRegistrationPetition
	err := row.Scan(&p.StudentID, &p.SectionID, &p.Purpose, &p.Status, &p.SubmittedAt, &p.ReviewedBy, &p.ReviewedAt)
	return p, err
}

func (s *Store) submitPetition(ctx context.Context, studentID, sectionID int64, purpose string) (CrossRegistrationPetition, error) {
	var p CrossRegistrationPetition
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		role, active, err := s.lockUser(ctx, tx, studentID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (role != "STUDENT" || !active)) {
			return ErrNotStudent
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO cross_registration_petitions (student_id, section_id, purpose)
			SELECT u.id, s.id, $3 FROM users u CROSS JOIN sections s
			WHERE u.id = $1 AND u.program_track = 'PROJECT_BASED' AND s.id = $2
				AND s.publication_status='PUBLISHED' AND (s.cohort_year IS NULL OR s.cohort_year=u.cohort_year)
				AND s.program_track = 'STANDARD' AND s.is_cross_enrollment_allowed
			ON CONFLICT (student_id, section_id) DO NOTHING`, studentID, sectionID, purpose)
		if err != nil {
			return err
		}
		p, err = scanPetition(tx.QueryRow(ctx, "SELECT "+petitionColumns+
			" FROM cross_registration_petitions WHERE student_id = $1 AND section_id = $2", studentID, sectionID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTrackRestricted
		}
		return err
	})
	return p, err
}

func (s *Store) listPetitions(ctx context.Context, studentID int64) ([]CrossRegistrationPetition, error) {
	rows, err := s.db.Query(ctx, "SELECT "+petitionColumns+`
		FROM cross_registration_petitions WHERE ($1::bigint = 0 OR student_id = $1)
		ORDER BY submitted_at DESC, section_id, student_id`, studentID)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]CrossRegistrationPetition{}, rows, func(row pgx.CollectableRow) (CrossRegistrationPetition, error) {
		return scanPetition(row)
	})
}

func (s *Store) reviewPetition(ctx context.Context, reviewerID, studentID, sectionID int64, status string) (CrossRegistrationPetition, error) {
	var p CrossRegistrationPetition
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		var err error
		p, err = scanPetition(tx.QueryRow(ctx, "SELECT "+petitionColumns+
			" FROM cross_registration_petitions WHERE student_id = $1 AND section_id = $2 FOR UPDATE", studentID, sectionID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPetitionNotFound
		}
		if err != nil {
			return err
		}
		if p.Status != "SUBMITTED" {
			return ErrPetitionReviewed
		}
		p, err = scanPetition(tx.QueryRow(ctx, `
			UPDATE cross_registration_petitions SET status = $3, reviewed_by = $4, reviewed_at = now()
			WHERE student_id = $1 AND section_id = $2 RETURNING `+petitionColumns, studentID, sectionID, status, reviewerID))
		return err
	})
	return p, err
}
