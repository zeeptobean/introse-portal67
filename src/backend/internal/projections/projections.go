package projections

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func For(service string) map[string]events.Handler {
	switch service {
	case routing.Academic:
		return map[string]events.Handler{"identity": User, "registration": academicRoster}
	case routing.Grades:
		return map[string]events.Handler{"identity": User, "academic": gradesCatalog, "registration": gradesRoster}
	case routing.Registration:
		return map[string]events.Handler{"identity": User, "academic": registrationCatalog, "grades": registrationGrade}
	case routing.Affairs:
		return map[string]events.Handler{"identity": User, "academic": affairsTerm}
	default:
		return nil
	}
}

// User projects only directory fields. Identity retains credential ownership.
func User(ctx context.Context, tx pgx.Tx, event events.Event) error {
	if event.Type != "identity.user.upserted" && event.Type != "identity.user.deactivated" {
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO users (id, institutional_id, full_name, email, role, is_active, version, public_id, program_track, cohort_year)
		SELECT id, institutional_id, full_name, email, role, is_active, version, public_id, program_track, cohort_year
		FROM jsonb_populate_record(NULL::users, $1)
		ON CONFLICT (id) DO UPDATE SET institutional_id = excluded.institutional_id,
			full_name = excluded.full_name, email = excluded.email, role = excluded.role,
			is_active = excluded.is_active, version = excluded.version,
			program_track = CASE WHEN $1::jsonb ? 'program_track' THEN excluded.program_track ELSE users.program_track END,
			cohort_year = CASE WHEN $1::jsonb ? 'cohort_year' THEN excluded.cohort_year ELSE users.cohort_year END
		WHERE users.version < excluded.version OR (users.version = excluded.version AND $1::jsonb ? 'program_track')`, event.Data)
	if err != nil {
		return err
	}
	return fillPublicID(ctx, tx, "users", "id", event.Data)
}

// academicRoster keeps the enrollment counts shown to lecturers.
func academicRoster(ctx context.Context, tx pgx.Tx, event events.Event) error {
	_, err := roster(ctx, tx, event)
	return err
}

// gradesRoster also flags a saved grade when its enrollment is cancelled, so
// staff can review it.
func gradesRoster(ctx context.Context, tx pgx.Tx, event events.Event) error {
	cancelled, err := roster(ctx, tx, event)
	if err != nil || cancelled == 0 {
		return err
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('portal67.trace_id', $1, true)", event.TraceID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE grades SET orphaned_at = now() WHERE enrollment_id = $1 AND orphaned_at IS NULL", cancelled)
	return err
}

// roster applies an enrollment change. It returns the enrollment ID when the
// change newly cancelled the enrollment, and 0 otherwise.
func roster(ctx context.Context, tx pgx.Tx, event events.Event) (int64, error) {
	if event.Type != "registration.enrollment.created" && event.Type != "registration.enrollment.cancelled" &&
		event.Type != "registration.enrollment.snapshot" {
		return 0, nil
	}
	if err := versionOne(event); err != nil {
		return 0, err
	}
	var row struct {
		ID           int64      `json:"enrollment_id"`
		StudentID    int64      `json:"student_id"`
		SectionID    int64      `json:"section_id"`
		Status       string     `json:"status"`
		RegisteredAt time.Time  `json:"registered_at"`
		CancelledAt  *time.Time `json:"cancelled_at"`
		Version      int64      `json:"version"`
		PublicID     *string    `json:"public_id"`
	}
	if err := json.Unmarshal(event.Data, &row); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO enrollments (id, student_id, section_id, status, registered_at, cancelled_at, version, public_id)
		OVERRIDING SYSTEM VALUE VALUES ($1, $2, $3, $4, $5, $6, $7, $8::text::uuid)
		ON CONFLICT (id) DO UPDATE SET status = excluded.status, registered_at = excluded.registered_at,
			cancelled_at = excluded.cancelled_at, version = excluded.version
		WHERE enrollments.version < excluded.version`, row.ID, row.StudentID, row.SectionID,
		row.Status, row.RegisteredAt, row.CancelledAt, row.Version, row.PublicID)
	if err != nil {
		return 0, err
	}
	if row.PublicID != nil {
		if err := fillPublicID(ctx, tx, "enrollments", "enrollment_id", event.Data); err != nil {
			return 0, err
		}
	}
	if tag.RowsAffected() == 0 || row.Status != "cancelled" {
		return 0, err
	}
	return row.ID, nil
}

var term = catalogRow{"terms", "code name starts_on ends_on grading_scale_id registration_opens_at registration_closes_at grading_closes_at version"}

func affairsTerm(ctx context.Context, tx pgx.Tx, event events.Event) error {
	if event.Type != "academic.term.upserted" {
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	return term.upsert(ctx, tx, event.Data, "")
}

type catalogRow struct{ table, fields string }

var catalog = map[string]catalogRow{
	"term":      term,
	"course":    {"courses", "code name credits kind version"},
	"section":   {"sections", "course_id term_id lecturer_id section_code capacity version public_id"},
	"classroom": {"classrooms", "room_code building campus room_capacity room_type version"},
	"schedule":  {"section_schedules", "section_id classroom_id session_type day_of_week start_period end_period version"},
	"exam":      {"exams", "section_id label starts_at ends_at room version"},
}

// registrationGrade records which enrollments have a grade, so registration
// refuses to cancel them. Academic published grade events before the grades
// schema split, and replays of its stream still carry the academic names.
func registrationGrade(ctx context.Context, tx pgx.Tx, event events.Event) error {
	switch event.Type {
	case "grades.grade.recorded", "grades.grade.snapshot", "academic.grade.recorded", "academic.grade.snapshot":
	default:
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	id, err := strconv.ParseInt(event.Aggregate.ID, 10, 64)
	if err != nil {
		return err
	}
	// Older producers allocated a separate ID for each attempt, so their
	// grades always refer to the first active version of that ID.
	var data struct {
		EnrollmentVersion int64 `json:"enrollment_version"`
	}
	data.EnrollmentVersion = 1
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO grades (enrollment_id, version, enrollment_version) VALUES ($1, $2, $3)
		ON CONFLICT (enrollment_id) DO UPDATE SET version = excluded.version, enrollment_version = excluded.enrollment_version
		WHERE grades.version < excluded.version`, id, event.Aggregate.Version, data.EnrollmentVersion)
	return err
}

// sectionLecturer is the teaching assignment that authorizes grade entry. Only
// grades projects it, so it is not in catalog, which registration projects.
var sectionLecturer = catalogRow{"section_lecturers", "section_id lecturer_id role assigned_at version"}

// gradesCatalog keeps the terms, courses, sections and teaching assignments
// that grading reads.
func gradesCatalog(ctx context.Context, tx pgx.Tx, event events.Event) error {
	entity := event.Aggregate.Type
	if entity == "section_lecturer" {
		return projectSectionLecturer(ctx, tx, event)
	}
	if (entity != "term" && entity != "course" && entity != "section") || event.Type != "academic."+entity+".upserted" {
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	return catalog[entity].upsert(ctx, tx, event.Data, "")
}

func registrationCatalog(ctx context.Context, tx pgx.Tx, event events.Event) error {
	if strings.HasPrefix(event.Type, "academic.grade.") {
		return registrationGrade(ctx, tx, event)
	}
	entity := event.Aggregate.Type
	row, ok := catalog[entity]
	deleted := event.Type == "academic."+entity+".deleted" && (entity == "exam" || entity == "schedule")
	if !ok || (!deleted && event.Type != "academic."+entity+".upserted") {
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	id, err := strconv.ParseInt(event.Aggregate.ID, 10, 64)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO catalog_versions (entity, id, version) VALUES ($1, $2, $3)
		ON CONFLICT (entity, id) DO UPDATE SET version = excluded.version
		WHERE catalog_versions.version < excluded.version`, entity, id, event.Aggregate.Version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if entity == "section" {
			return fillPublicID(ctx, tx, "sections", "id", event.Data)
		}
		return nil
	}
	if deleted {
		_, err := tx.Exec(ctx, "DELETE FROM "+row.table+" WHERE id = $1 AND version < $2", id, event.Aggregate.Version)
		return err
	}
	if entity == "section" {
		return projectSection(ctx, tx, row, id, event.Data)
	}
	if err := row.upsert(ctx, tx, event.Data, ""); err != nil {
		return err
	}
	if entity == "course" {
		_, err = tx.Exec(ctx, `UPDATE courses SET
			department_id=CASE WHEN $2::jsonb ? 'department_id' THEN ($2->>'department_id')::bigint ELSE department_id END,
			has_lab = coalesce(($2::jsonb->>'has_lab')::boolean, has_lab) WHERE id = $1`,
			id, event.Data)
	}
	return err
}

func projectSection(ctx context.Context, tx pgx.Tx, row catalogRow, id int64, data json.RawMessage) error {
	// Match the registration lock order when the projected section already exists.
	if _, err := tx.Exec(ctx, "SELECT 1 FROM section_seats WHERE section_id = $1 FOR UPDATE", id); err != nil {
		return err
	}
	if err := row.upsert(ctx, tx, data, "capacity"); err != nil {
		return err
	}
	var value struct {
		Capacity int32 `json:"capacity"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var effective int32
	err := tx.QueryRow(ctx, `
		INSERT INTO section_seats (section_id, capacity) VALUES ($1, $2)
		ON CONFLICT (section_id) DO UPDATE SET
			capacity = greatest(excluded.capacity, section_seats.active_count),
			pending_capacity = CASE WHEN excluded.capacity < section_seats.active_count THEN excluded.capacity END
		RETURNING capacity`, id, value.Capacity).Scan(&effective)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE sections SET capacity = $2,
			publication_status=coalesce($3::jsonb->>'publication_status',publication_status),
			cohort_year=CASE WHEN $3::jsonb ? 'cohort_year' THEN ($3->>'cohort_year')::smallint ELSE cohort_year END,
			program_track = coalesce($3::jsonb->>'program_track', program_track),
			is_cross_enrollment_allowed = coalesce(($3::jsonb->>'is_cross_enrollment_allowed')::boolean, is_cross_enrollment_allowed)
		WHERE id = $1`, id, effective, data)
	return err
}

func (r catalogRow) upsert(ctx context.Context, tx pgx.Tx, data json.RawMessage, preserve string) error {
	fields := strings.Fields(r.fields)
	updates := make([]string, 0, len(fields))
	for _, field := range fields {
		if field != preserve && field != "public_id" {
			updates = append(updates, field+" = excluded."+field)
		}
	}
	columns := "id, " + strings.Join(fields, ", ")
	// Table and column names are declared in this package.
	query := "INSERT INTO " + r.table + " (" + columns + ") OVERRIDING SYSTEM VALUE " +
		"SELECT " + columns + " FROM jsonb_populate_record(NULL::" + r.table + ", $1) " +
		"ON CONFLICT (id) DO UPDATE SET " + strings.Join(updates, ", ") + " WHERE " + r.table + ".version < excluded.version"
	_, err := tx.Exec(ctx, query, data)
	if err == nil && r.table == "sections" {
		return fillPublicID(ctx, tx, r.table, "id", data)
	}
	return err
}

// A retained v1 event without a UUID can never erase an owner value. A
// snapshot with the same version can supply an ID to a historical row.
func fillPublicID(ctx context.Context, tx pgx.Tx, table, idField string, data json.RawMessage) error {
	query := "UPDATE " + pgx.Identifier{table}.Sanitize() + " SET public_id = ($1::jsonb->>'public_id')::uuid" +
		" WHERE id = ($1::jsonb->>$2::text)::bigint AND public_id IS NULL AND $1::jsonb->>'public_id' IS NOT NULL"
	_, err := tx.Exec(ctx, query, data, idField)
	return err
}

func versionOne(event events.Event) error {
	if event.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema version %d for %s", event.SchemaVersion, event.Type)
	}
	return nil
}

func projectSectionLecturer(ctx context.Context, tx pgx.Tx, event events.Event) error {
	if event.Type != "academic.section_lecturer.upserted" && event.Type != "academic.section_lecturer.deleted" {
		return nil
	}
	if err := versionOne(event); err != nil {
		return err
	}
	if event.Type == "academic.section_lecturer.upserted" {
		return sectionLecturer.upsert(ctx, tx, event.Data, "")
	}
	id, err := strconv.ParseInt(event.Aggregate.ID, 10, 64)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "DELETE FROM section_lecturers WHERE id = $1 AND version < $2", id, event.Aggregate.Version)
	return err
}
