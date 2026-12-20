package academics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/dbx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/term"
)

// Store holds the database dependency for course registration, scheduling, and academic results.
type Store struct {
	db                *pgxpool.Pool
	useSeatProjection bool
}

func NewRegistrationStore(db *pgxpool.Pool) *Store {
	return &Store{db: db, useSeatProjection: true}
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return dbx.WithTx(ctx, s.db, fn)
}

const termColumns = term.Columns + ", t.registration_opens_at, t.registration_closes_at, t.grading_closes_at"

func termDest(t *Term) []any {
	return append(term.Dest(&t.Term), &t.RegistrationOpensAt, &t.RegistrationClosesAt, &t.GradingClosesAt)
}

func (s *Store) listTerms(ctx context.Context) ([]Term, error) {
	rows, err := s.db.Query(ctx, "SELECT "+termColumns+" FROM terms t ORDER BY t.starts_on DESC")
	if err != nil {
		return nil, fmt.Errorf("list terms: %w", err)
	}
	terms, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Term, error) {
		var t Term
		err := row.Scan(termDest(&t)...)
		return t, err
	})
	if err != nil {
		return nil, fmt.Errorf("list terms: %w", err)
	}
	return terms, nil
}

// sectionQuery selects sections with the current number of active
// enrollments. $1 is the viewing student's ID (0 for none), used to report
// that student's active enrollment in each section. For a lecturer's own list,
// $5 is the lecturer, and only sections they are assigned to are selected,
// with their teaching role. Other lists leave $5 NULL and never read the
// assignments, which only the academic and grades schemas hold.
func sectionQuery(forLecturer bool) string {
	role, join := "NULL::text", ""
	if forLecturer {
		role = "sl.role"
		join = " JOIN section_lecturers sl ON sl.section_id = s.id AND sl.lecturer_id = $5"
	}
	return `
	SELECT s.id, s.public_id::text, ` + termColumns + `,
		c.id, c.code, c.name, c.credits, c.kind,
		s.publication_status, c.department_id, s.cohort_year, s.section_code, u.id, u.full_name, s.capacity, s.program_track, s.is_cross_enrollment_allowed, c.has_lab,
		(SELECT count(*) FROM enrollments e
			WHERE e.section_id = s.id AND e.status = 'enrolled')::int,
		(SELECT e.id FROM enrollments e
			WHERE e.section_id = s.id AND e.student_id = $1 AND e.status = 'enrolled'),
		` + role + `
	FROM sections s
	JOIN terms t ON t.id = s.term_id
	JOIN courses c ON c.id = s.course_id
	JOIN users u ON u.id = s.lecturer_id` + join
}

func scanSection(row pgx.CollectableRow) (Section, error) {
	var sec Section
	dest := append([]any{&sec.ID, &sec.PublicID}, termDest(&sec.Term)...)
	dest = append(dest,
		&sec.Course.ID, &sec.Course.Code, &sec.Course.Name, &sec.Course.Credits, &sec.Course.Kind,
		&sec.PublicationStatus, &sec.DepartmentID, &sec.CohortYear, &sec.SectionCode, &sec.Lecturer.ID, &sec.Lecturer.FullName, &sec.Capacity, &sec.ProgramTrack, &sec.CrossEnrollmentAllowed, &sec.HasLab,
		&sec.EnrolledCount, &sec.EnrollmentID, &sec.TeachingRole)
	if err := row.Scan(dest...); err != nil {
		return Section{}, err
	}
	sec.SeatsAvailable = max(sec.Capacity-sec.EnrolledCount, 0)
	return sec, nil
}

func (s *Store) sectionByPublicID(ctx context.Context, publicID string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, "SELECT id FROM sections WHERE public_id = $1::text::uuid", publicID).Scan(&id)
	return id, err
}

func (s *Store) enrollmentByPublicID(ctx context.Context, publicID string) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, "SELECT id FROM enrollments WHERE public_id = $1::text::uuid", publicID).Scan(&id)
	return id, err
}

// listSections returns sections matching the filter with their schedules.
// lecturerID restricts the list to the sections a lecturer is assigned to when
// non-zero.
func (s *Store) listSections(ctx context.Context, f SectionFilter, studentID, lecturerID int64) ([]Section, error) {
	var kind *string
	if f.Kind != nil {
		k := string(*f.Kind)
		kind = &k
	}
	var lecturer *int64
	if lecturerID != 0 {
		lecturer = &lecturerID
	}
	lecturerFilter := "$5::bigint IS NULL"
	if lecturer != nil {
		lecturerFilter = "$5::bigint IS NOT NULL"
	}
	trackFilter := ""
	if studentID != 0 {
		trackFilter = ` AND EXISTS (SELECT 1 FROM users student WHERE student.id = $1 AND student.is_active
			AND (s.cohort_year IS NULL OR s.cohort_year=student.cohort_year)
			AND (s.program_track = coalesce(student.program_track, 'STANDARD')
				OR (student.program_track = 'PROJECT_BASED' AND s.program_track = 'STANDARD'
					AND s.is_cross_enrollment_allowed)))`
	}
	rows, err := s.db.Query(ctx, sectionQuery(lecturer != nil)+`
		WHERE ($2::bigint IS NULL OR s.term_id = $2)
			AND ($3::text IS NULL OR c.kind = $3)
			AND (c.code ILIKE $4 OR c.name ILIKE $4)
			AND ($9 OR s.publication_status='PUBLISHED')
			AND ($6::bigint IS NULL OR c.department_id=$6)
			AND ($7::smallint IS NULL OR s.cohort_year IS NULL OR s.cohort_year=$7)
			AND ($8::text='' OR EXISTS (SELECT 1 FROM section_schedules m JOIN classrooms r ON r.id=m.classroom_id
				WHERE m.section_id=s.id AND r.campus=$8))
			AND `+lecturerFilter+trackFilter+`
		ORDER BY t.starts_on DESC, c.code, s.section_code`,
		studentID, f.TermID, kind, dbx.ContainsPattern(f.Query), lecturer, f.DepartmentID, f.CohortYear, f.Campus, f.IncludeUnpublished || lecturer != nil)
	if err != nil {
		return nil, fmt.Errorf("list sections: %w", err)
	}
	sections, err := pgx.CollectRows(rows, scanSection)
	if err != nil {
		return nil, fmt.Errorf("list sections: %w", err)
	}
	if err := s.attachSchedules(ctx, sections); err != nil {
		return nil, err
	}
	return sections, nil
}

func (s *Store) attachSchedules(ctx context.Context, sections []Section) error {
	if len(sections) == 0 {
		return nil
	}
	ids := make([]int64, len(sections))
	for i, sec := range sections {
		ids[i] = sec.ID
	}
	rows, err := s.db.Query(ctx, `
		SELECT m.section_id, `+scheduleColumns+`
		FROM section_schedules m
		JOIN classrooms r ON r.id = m.classroom_id
		WHERE m.section_id = ANY($1)
		ORDER BY m.day_of_week, m.start_period, m.id`, ids)
	if err != nil {
		return fmt.Errorf("list schedules: %w", err)
	}
	bySection := make(map[int64][]Schedule)
	var sectionID int64
	var m Schedule
	_, err = pgx.ForEachRow(rows, append([]any{&sectionID}, scheduleDest(&m)...), func() error {
		bySection[sectionID] = append(bySection[sectionID], m)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list schedules: %w", err)
	}
	for i := range sections {
		sections[i].Schedules = bySection[sections[i].ID]
		if sections[i].Schedules == nil {
			sections[i].Schedules = []Schedule{}
		}
	}
	return nil
}

// scheduleColumns selects a schedule m with its classroom r, in the order of
// scheduleDest.
const scheduleColumns = `m.id, m.session_type, m.day_of_week, m.start_period, m.end_period,
	r.id, r.room_code, r.building, r.campus`

func scheduleDest(m *Schedule) []any {
	return []any{&m.ID, &m.SessionType, &m.DayOfWeek, &m.StartPeriod, &m.EndPeriod,
		&m.Classroom.ID, &m.Classroom.RoomCode, &m.Classroom.Building, &m.Classroom.Campus}
}

// lockUser locks the user's row so that one student's registration changes
// run one at a time. It must be the first lock taken by those transactions.
func (s *Store) lockUser(ctx context.Context, tx pgx.Tx, id int64) (role string, active bool, err error) {
	err = tx.QueryRow(ctx, "SELECT role, is_active FROM users WHERE id = $1 FOR UPDATE", id).Scan(&role, &active)
	if err != nil {
		return "", false, fmt.Errorf("lock user %d: %w", id, err)
	}
	return role, active, nil
}

type lockedSection struct {
	CourseID             int64
	TermID               int64
	LecturerID           int64
	Capacity             int32
	RegistrationOpensAt  time.Time
	RegistrationClosesAt time.Time
	ProgramTrack         string
	CrossEnrollment      bool
	HasLab               bool
}

// lockSection locks the section row. Seat counting must happen while the lock
// is held so concurrent registrations cannot exceed the capacity.
func (s *Store) lockSection(ctx context.Context, tx pgx.Tx, id int64) (lockedSection, error) {
	return s.readSection(ctx, tx, id, true)
}

// readSection reads the section, holding its row lock when lock is set.
func (s *Store) readSection(ctx context.Context, tx pgx.Tx, id int64, lock bool) (lockedSection, error) {
	var sec lockedSection
	query := `
		SELECT s.course_id, s.term_id, s.lecturer_id, s.capacity, t.registration_opens_at, t.registration_closes_at,
			s.program_track, s.is_cross_enrollment_allowed, c.has_lab
		FROM sections s JOIN terms t ON t.id = s.term_id JOIN courses c ON c.id = s.course_id
		WHERE s.id = $1`
	if s.useSeatProjection {
		query = `
			SELECT s.course_id, s.term_id, s.lecturer_id, seats.capacity, t.registration_opens_at, t.registration_closes_at,
				s.program_track, s.is_cross_enrollment_allowed, c.has_lab
			FROM section_seats seats JOIN sections s ON s.id = seats.section_id JOIN terms t ON t.id = s.term_id
			JOIN courses c ON c.id = s.course_id
			WHERE seats.section_id = $1`
	}
	if lock && s.useSeatProjection {
		query += " FOR UPDATE OF seats"
	} else if lock {
		query += " FOR UPDATE OF s"
	}
	err := tx.QueryRow(ctx, query, id).
		Scan(&sec.CourseID, &sec.TermID, &sec.LecturerID, &sec.Capacity,
			&sec.RegistrationOpensAt, &sec.RegistrationClosesAt, &sec.ProgramTrack, &sec.CrossEnrollment, &sec.HasLab)
	if err != nil {
		return lockedSection{}, fmt.Errorf("lock section %d: %w", id, err)
	}
	return sec, nil
}

// activelyEnrolled reports whether the student has an active enrollment in
// the section. Cancelled enrollments are history and do not count.
func (s *Store) activelyEnrolled(ctx context.Context, tx pgx.Tx, studentID, sectionID int64) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM enrollments
			WHERE student_id = $1 AND section_id = $2 AND status = 'enrolled'
		)`, studentID, sectionID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check enrollment: %w", err)
	}
	return exists, nil
}

// enrolledInCourse reports whether the student actively takes another section
// of the course in the term.
func (s *Store) enrolledInCourse(ctx context.Context, tx pgx.Tx, studentID, courseID, termID, sectionID int64) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM enrollments e JOIN sections s ON s.id = e.section_id
			WHERE e.student_id = $1 AND e.status = 'enrolled'
				AND s.course_id = $2 AND s.term_id = $3 AND s.id <> $4
		)`, studentID, courseID, termID, sectionID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check course enrollment: %w", err)
	}
	return exists, nil
}

func (s *Store) countActive(ctx context.Context, tx pgx.Tx, sectionID int64) (int32, error) {
	var n int32
	query := "SELECT count(*)::int FROM enrollments WHERE section_id = $1 AND status = 'enrolled'"
	if s.useSeatProjection {
		query = "SELECT active_count FROM section_seats WHERE section_id = $1"
	}
	err := tx.QueryRow(ctx, query, sectionID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count enrollments in section %d: %w", sectionID, err)
	}
	return n, nil
}

// scheduleConflicts returns the student's active schedules that overlap any
// schedule of the section: same day, a shared period, and term date ranges
// that share at least one occurrence of that day. Back-to-back periods do
// not clash.
func (s *Store) scheduleConflicts(ctx context.Context, tx pgx.Tx, studentID, sectionID int64) ([]Conflict, error) {
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT c.code, s.section_code, m.day_of_week, m.start_period, m.end_period, r.room_code
		FROM section_schedules nm
		JOIN sections ns ON ns.id = nm.section_id
		JOIN terms nt ON nt.id = ns.term_id
		JOIN enrollments e ON e.student_id = $1 AND e.status = 'enrolled'
		JOIN sections s ON s.id = e.section_id
		JOIN terms t ON t.id = s.term_id
		JOIN courses c ON c.id = s.course_id
		JOIN section_schedules m ON m.section_id = s.id
		JOIN classrooms r ON r.id = m.classroom_id
		WHERE nm.section_id = $2
			AND s.id <> $2
			AND m.day_of_week = nm.day_of_week
			AND m.start_period <= nm.end_period AND nm.start_period <= m.end_period
			AND EXISTS (
				SELECT 1
				FROM generate_series(greatest(t.starts_on, nt.starts_on)::timestamp,
					least(t.ends_on, nt.ends_on)::timestamp, interval '1 day') AS d
				WHERE extract(isodow FROM d) + 1 = m.day_of_week
			)
		ORDER BY c.code, s.section_code, m.day_of_week, m.start_period`, studentID, sectionID)
	if err != nil {
		return nil, fmt.Errorf("check schedule conflicts: %w", err)
	}
	conflicts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Conflict, error) {
		var c Conflict
		err := row.Scan(&c.CourseCode, &c.SectionCode, &c.DayOfWeek, &c.StartPeriod, &c.EndPeriod, &c.RoomCode)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("check schedule conflicts: %w", err)
	}
	return conflicts, nil
}

func (s *Store) insertEnrollment(ctx context.Context, tx pgx.Tx, studentID, sectionID int64) (enrollmentState, error) {
	state, err := readEnrollmentState(tx.QueryRow(ctx, `
		INSERT INTO enrollments (student_id, section_id) VALUES ($1, $2)
		ON CONFLICT (student_id, section_id) WHERE NOT historical DO UPDATE SET
			status = 'enrolled', registered_at = now(), cancelled_at = NULL, version = enrollments.version + 1
		WHERE enrollments.status = 'cancelled'
		RETURNING `+enrollmentStateColumns, studentID, sectionID))
	if err != nil {
		return enrollmentState{}, fmt.Errorf("insert enrollment: %w", err)
	}
	return state, nil
}

// enrollmentSection returns the section and status of the student's
// enrollment, or pgx.ErrNoRows when it does not belong to the student.
func (s *Store) enrollmentSection(ctx context.Context, tx pgx.Tx, enrollmentID, studentID int64) (sectionID int64, status string, err error) {
	err = tx.QueryRow(ctx, "SELECT section_id, status FROM enrollments WHERE id = $1 AND student_id = $2",
		enrollmentID, studentID).Scan(&sectionID, &status)
	if err != nil {
		return 0, "", fmt.Errorf("find enrollment %d: %w", enrollmentID, err)
	}
	return sectionID, status, nil
}

func (s *Store) hasGrade(ctx context.Context, tx pgx.Tx, enrollmentID int64) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM grades g JOIN enrollments e ON e.id = g.enrollment_id
			WHERE e.id = $1 AND e.version = g.enrollment_version)`, enrollmentID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check grade for enrollment %d: %w", enrollmentID, err)
	}
	return exists, nil
}

func (s *Store) cancelEnrollment(ctx context.Context, tx pgx.Tx, id int64) (enrollmentState, error) {
	state, err := readEnrollmentState(tx.QueryRow(ctx, `
		UPDATE enrollments SET status = 'cancelled', cancelled_at = now(), version = version + 1
		WHERE id = $1 RETURNING `+enrollmentStateColumns, id))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "P6701" {
			return enrollmentState{}, ErrAlreadyGraded
		}
		return enrollmentState{}, fmt.Errorf("cancel enrollment %d: %w", id, err)
	}
	return state, nil
}

const enrollmentQuery = `
	SELECT e.id, e.public_id::text, e.status, e.registered_at, e.cancelled_at, s.id, s.public_id::text, s.section_code, ` + termColumns + `,
		c.id, c.code, c.name, c.credits, c.kind, u.full_name,
		EXISTS (SELECT 1 FROM grades g WHERE g.enrollment_id = e.id AND g.enrollment_version = e.version)
	FROM enrollments e
	JOIN sections s ON s.id = e.section_id
	JOIN terms t ON t.id = s.term_id
	JOIN courses c ON c.id = s.course_id
	JOIN users u ON u.id = s.lecturer_id`

func scanEnrollment(row pgx.CollectableRow) (Enrollment, error) {
	var e Enrollment
	dest := []any{&e.ID, &e.PublicID, &e.Status, &e.RegisteredAt, &e.CancelledAt, &e.SectionID, &e.SectionPublicID, &e.SectionCode}
	dest = append(dest, termDest(&e.Term)...)
	dest = append(dest, &e.Course.ID, &e.Course.Code, &e.Course.Name, &e.Course.Credits, &e.Course.Kind,
		&e.LecturerName, &e.Graded)
	err := row.Scan(dest...)
	return e, err
}

func (s *Store) enrollmentByID(ctx context.Context, id int64) (Enrollment, error) {
	rows, err := s.db.Query(ctx, enrollmentQuery+" WHERE e.id = $1", id)
	if err != nil {
		return Enrollment{}, fmt.Errorf("find enrollment %d: %w", id, err)
	}
	e, err := pgx.CollectExactlyOneRow(rows, scanEnrollment)
	if err != nil {
		return Enrollment{}, fmt.Errorf("find enrollment %d: %w", id, err)
	}
	return e, nil
}

func (s *Store) studentEnrollments(ctx context.Context, studentID int64, termID *int64) ([]Enrollment, error) {
	rows, err := s.db.Query(ctx, enrollmentQuery+`
		WHERE e.student_id = $1 AND ($2::bigint IS NULL OR s.term_id = $2)
		ORDER BY t.starts_on DESC, e.status DESC, c.code, e.registered_at DESC, e.id DESC`, studentID, termID)
	if err != nil {
		return nil, fmt.Errorf("list enrollments: %w", err)
	}
	enrollments, err := pgx.CollectRows(rows, scanEnrollment)
	if err != nil {
		return nil, fmt.Errorf("list enrollments: %w", err)
	}
	return enrollments, nil
}

func (s *Store) timetable(ctx context.Context, studentID int64, termID *int64) ([]TimetableEntry, error) {
	rows, err := s.db.Query(ctx, `
		SELECT `+scheduleColumns+`,
			e.id, s.id, s.section_code, `+termColumns+`, c.code, c.name, u.full_name
		FROM enrollments e
		JOIN sections s ON s.id = e.section_id
		JOIN terms t ON t.id = s.term_id
		JOIN courses c ON c.id = s.course_id
		JOIN users u ON u.id = s.lecturer_id
		JOIN section_schedules m ON m.section_id = s.id
		JOIN classrooms r ON r.id = m.classroom_id
		WHERE e.student_id = $1 AND e.status = 'enrolled' AND ($2::bigint IS NULL OR s.term_id = $2)
		ORDER BY t.starts_on, m.day_of_week, m.start_period, c.code`, studentID, termID)
	if err != nil {
		return nil, fmt.Errorf("list timetable: %w", err)
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (TimetableEntry, error) {
		var te TimetableEntry
		dest := append(scheduleDest(&te.Schedule), &te.EnrollmentID, &te.SectionID, &te.SectionCode)
		dest = append(dest, termDest(&te.Term)...)
		dest = append(dest, &te.CourseCode, &te.CourseName, &te.LecturerName)
		err := row.Scan(dest...)
		return te, err
	})
	if err != nil {
		return nil, fmt.Errorf("list timetable: %w", err)
	}
	return entries, nil
}

func (s *Store) exams(ctx context.Context, studentID int64, termID *int64) ([]ExamEntry, error) {
	rows, err := s.db.Query(ctx, `
		SELECT x.id, x.label, x.starts_at, x.ends_at, x.room, s.id, s.section_code, `+termColumns+`, c.code, c.name
		FROM enrollments e
		JOIN sections s ON s.id = e.section_id
		JOIN terms t ON t.id = s.term_id
		JOIN courses c ON c.id = s.course_id
		JOIN exams x ON x.section_id = s.id
		WHERE e.student_id = $1 AND e.status = 'enrolled' AND ($2::bigint IS NULL OR s.term_id = $2)
		ORDER BY x.starts_at, c.code`, studentID, termID)
	if err != nil {
		return nil, fmt.Errorf("list exams: %w", err)
	}
	exams, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ExamEntry, error) {
		var x ExamEntry
		dest := []any{&x.ID, &x.Label, &x.StartsAt, &x.EndsAt, &x.Room, &x.SectionID, &x.SectionCode}
		dest = append(dest, termDest(&x.Term)...)
		dest = append(dest, &x.CourseCode, &x.CourseName)
		err := row.Scan(dest...)
		return x, err
	})
	if err != nil {
		return nil, fmt.Errorf("list exams: %w", err)
	}
	return exams, nil
}

// results returns the student's active enrollments with their grade mapped
// through the term's grading scale (the band with the greatest lower bound
// not above the score).
func (s *Store) results(ctx context.Context, studentID int64) ([]CourseResult, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.id, `+termColumns+`, c.id, c.code, c.name, c.credits, c.kind, s.section_code,
			g.score::float8, b.letter_grade, b.grade_points::float8, s.id,
            CASE WHEN g.score IS NULL THEN 'UNPUBLISHED' WHEN sh.status='FINALIZED' THEN 'FINALIZED' ELSE 'LEGACY' END,
            (SELECT max(ev.created_at) FROM grade_sheet_events ev WHERE ev.section_id=s.id AND ev.status='FINALIZED')
		FROM enrollments e
		JOIN sections s ON s.id = e.section_id
		JOIN terms t ON t.id = s.term_id
		JOIN courses c ON c.id = s.course_id
		LEFT JOIN grades g ON g.enrollment_id = e.id AND g.enrollment_version = e.version
		LEFT JOIN grade_sheets sh ON sh.section_id=s.id
        LEFT JOIN LATERAL (
            SELECT gb.letter_grade, gb.grade_points
			FROM grade_bands gb
			WHERE gb.grading_scale_id = t.grading_scale_id AND gb.lower_bound <= g.score
			ORDER BY gb.lower_bound DESC
			LIMIT 1
		) b ON true
		WHERE e.student_id = $1 AND e.status = 'enrolled'
		ORDER BY t.starts_on, c.code`, studentID)
	if err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}
	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CourseResult, error) {
		var r CourseResult
		dest := append([]any{&r.EnrollmentID}, termDest(&r.Term)...)
		dest = append(dest, &r.Course.ID, &r.Course.Code, &r.Course.Name, &r.Course.Credits, &r.Course.Kind,
			&r.SectionCode, &r.Score, &r.LetterGrade, &r.GradePoints, &r.SectionID, &r.PublicationStatus, &r.FinalizedAt)
		err := row.Scan(dest...)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list results: %w", err)
	}
	return results, nil
}

// teachingRoleQuery selects the lecturer's ($2) assignment on the section ($1),
// NULL when they have none. The grades projection may briefly hold an old
// row for the same lecturer, so the newest assignment wins.
const teachingRoleQuery = `(SELECT sl.role FROM section_lecturers sl
	WHERE sl.section_id = s.id AND sl.lecturer_id = $2 ORDER BY sl.id DESC LIMIT 1)`

// lockSectionShared returns the lecturer's teaching role on the section (nil
// when unassigned) and the term's grading deadline, and holds a share lock so
// that enrollments cannot be cancelled while grades are written.
func (s *Store) lockSectionShared(ctx context.Context, tx pgx.Tx, sectionID, lecturerID int64) (role *TeachingRole, gradingClosesAt time.Time, err error) {
	err = tx.QueryRow(ctx, `
		SELECT `+teachingRoleQuery+`, t.grading_closes_at
		FROM sections s JOIN terms t ON t.id = s.term_id
		WHERE s.id = $1
		FOR SHARE OF s`, sectionID, lecturerID).Scan(&role, &gradingClosesAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("lock section %d: %w", sectionID, err)
	}
	return role, gradingClosesAt, nil
}

// teachingRole returns the lecturer's role on the section, nil when they are
// not assigned, or pgx.ErrNoRows (wrapped) when the section does not exist.
func (s *Store) teachingRole(ctx context.Context, sectionID, lecturerID int64) (*TeachingRole, error) {
	var role *TeachingRole
	err := s.db.QueryRow(ctx, "SELECT "+teachingRoleQuery+" FROM sections s WHERE s.id = $1",
		sectionID, lecturerID).Scan(&role)
	if err != nil {
		return nil, fmt.Errorf("find section %d: %w", sectionID, err)
	}
	return role, nil
}

// sectionLecturers lists the teaching staff of a section, primary lecturer
// first.
func (s *Store) sectionLecturers(ctx context.Context, sectionID int64) ([]SectionLecturer, error) {
	var exists bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM sections WHERE id = $1)", sectionID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("find section %d: %w", sectionID, err)
	}
	if !exists {
		return nil, ErrSectionNotFound
	}
	rows, err := s.db.Query(ctx, `
		SELECT u.id, u.full_name, sl.role, sl.assigned_at
		FROM section_lecturers sl JOIN users u ON u.id = sl.lecturer_id
		WHERE sl.section_id = $1
		ORDER BY array_position(ARRAY['PRIMARY', 'CO_LECTURER', 'TA'], sl.role), u.full_name, u.id`, sectionID)
	if err != nil {
		return nil, fmt.Errorf("list section lecturers: %w", err)
	}
	lecturers, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (SectionLecturer, error) {
		var l SectionLecturer
		err := row.Scan(&l.ID, &l.FullName, &l.Role, &l.AssignedAt)
		return l, err
	})
	if err != nil {
		return nil, fmt.Errorf("list section lecturers: %w", err)
	}
	return lecturers, nil
}

// assignLecturers replaces the teaching staff of a section. The section's
// lecturer_id follows the PRIMARY entry, and a database trigger moves the
// PRIMARY assignment with it. Every lecturer must be an active LECTURER.
func (s *Store) assignLecturers(ctx context.Context, sectionID int64, staff []LecturerAssignment) error {
	return s.withTx(ctx, func(tx pgx.Tx) error { return replaceLecturers(ctx, tx, sectionID, staff) })
}

func replaceLecturers(ctx context.Context, tx pgx.Tx, sectionID int64, staff []LecturerAssignment) error {
	ids := make([]int64, len(staff))
	roles := make([]string, len(staff))
	var primary int64
	for i, a := range staff {
		ids[i], roles[i] = a.LecturerID, string(a.Role)
		if a.Role == TeachingPrimary {
			primary = a.LecturerID
		}
	}
	var current int64
	err := tx.QueryRow(ctx, "SELECT lecturer_id FROM sections WHERE id = $1 FOR UPDATE", sectionID).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSectionNotFound
	}
	if err != nil {
		return fmt.Errorf("lock section %d: %w", sectionID, err)
	}
	var lecturers int
	if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM users WHERE id = ANY($1) AND role = 'LECTURER' AND is_active`, ids).Scan(&lecturers); err != nil {
		return fmt.Errorf("check lecturers: %w", err)
	}
	if lecturers != len(ids) {
		return &AssignmentError{Message: "every assigned user must be an active lecturer"}
	}
	if current != primary {
		if _, err := tx.Exec(ctx, "UPDATE sections SET lecturer_id = $2 WHERE id = $1", sectionID, primary); err != nil {
			return fmt.Errorf("change primary lecturer: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `
			DELETE FROM section_lecturers WHERE section_id = $1 AND lecturer_id <> ALL($2)`, sectionID, ids); err != nil {
		return fmt.Errorf("remove section lecturers: %w", err)
	}
	_, err = tx.Exec(ctx, `
			INSERT INTO section_lecturers AS sl (section_id, lecturer_id, role)
			SELECT $1, a.lecturer_id, a.role FROM unnest($2::bigint[], $3::text[]) AS a (lecturer_id, role)
			ON CONFLICT (section_id, lecturer_id) DO UPDATE SET role = excluded.role
			WHERE sl.role <> excluded.role`, sectionID, ids, roles)
	if err != nil {
		return fmt.Errorf("assign section lecturers: %w", err)
	}
	return nil
}

func (s *Store) roster(ctx context.Context, sectionID int64) ([]RosterEntry, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.id, e.public_id::text, u.id, u.public_id::text, u.institutional_id, u.full_name, u.email,
			coalesce(d.score, g.score)::float8, coalesce(d.graded_at, g.updated_at)
		FROM enrollments e
		JOIN users u ON u.id = e.student_id
		LEFT JOIN grades g ON g.enrollment_id = e.id AND g.enrollment_version = e.version
		LEFT JOIN grade_sheets sh ON sh.section_id = e.section_id AND sh.total_only AND sh.status <> 'FINALIZED'
		LEFT JOIN component_grades d ON d.section_id = sh.section_id AND d.enrollment_id = e.id
			AND d.enrollment_version = e.version AND d.component_name = 'Total'
		WHERE e.section_id = $1 AND e.status = 'enrolled'
		ORDER BY u.full_name, u.id`, sectionID)
	if err != nil {
		return nil, fmt.Errorf("list roster: %w", err)
	}
	roster, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RosterEntry, error) {
		var r RosterEntry
		err := row.Scan(&r.EnrollmentID, &r.EnrollmentPublicID, &r.StudentID, &r.StudentPublicID,
			&r.InstitutionalID, &r.FullName, &r.Email, &r.Score, &r.GradedAt)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list roster: %w", err)
	}
	return roster, nil
}

// saveGrade sets the enrollment's current score and appends it to the grade
// history. Saving the score the enrollment already has changes nothing, so
// resubmitting a whole roster does not rewrite graded_by or add revisions.
func (s *Store) saveGrade(ctx context.Context, tx pgx.Tx, enrollmentID, lecturerID int64, score float64, source string) error {
	_, err := tx.Exec(ctx, `
		WITH saved AS (
			INSERT INTO grades (enrollment_id, enrollment_version, score, graded_by, updated_at,grade_source)
			SELECT id, version, $2, $3, now(),$4 FROM enrollments WHERE id = $1 AND status = 'enrolled'
			ON CONFLICT (enrollment_id) DO UPDATE
			SET grade_source=EXCLUDED.grade_source,score = EXCLUDED.score, graded_by = EXCLUDED.graded_by, updated_at = EXCLUDED.updated_at,
				enrollment_version = EXCLUDED.enrollment_version
			WHERE grades.score IS DISTINCT FROM EXCLUDED.score OR grades.enrollment_version <> EXCLUDED.enrollment_version
			RETURNING enrollment_id, score, graded_by, updated_at
		)
		INSERT INTO grade_revisions (enrollment_id, score, graded_by, created_at)
		SELECT enrollment_id, score, graded_by, updated_at FROM saved`,
		enrollmentID, score, lecturerID, source)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "P6702" {
			return ErrGradeSheetConflict
		}
		return fmt.Errorf("save grade for enrollment %d: %w", enrollmentID, err)
	}
	return nil
}

// gradeHistory returns every saved score of the section's enrollments,
// including enrollments that are no longer active, oldest first.
func (s *Store) gradeHistory(ctx context.Context, sectionID int64) ([]GradeRevision, error) {
	rows, err := s.db.Query(ctx, `
		SELECT r.id, e.id, st.id, st.full_name, r.score::float8, l.id, l.full_name, r.created_at, r.component_name, r.previous_score::float8
		FROM grade_revisions r
		JOIN enrollments e ON e.id = r.enrollment_id
		JOIN users st ON st.id = e.student_id
		JOIN users l ON l.id = r.graded_by
		WHERE e.section_id = $1
		ORDER BY r.created_at, r.id`, sectionID)
	if err != nil {
		return nil, fmt.Errorf("list grade history of section %d: %w", sectionID, err)
	}
	revisions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (GradeRevision, error) {
		var r GradeRevision
		err := row.Scan(&r.ID, &r.EnrollmentID, &r.StudentID, &r.FullName, &r.Score,
			&r.GradedBy.ID, &r.GradedBy.FullName, &r.CreatedAt, &r.Component, &r.PreviousScore)
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("list grade history of section %d: %w", sectionID, err)
	}
	return revisions, nil
}
