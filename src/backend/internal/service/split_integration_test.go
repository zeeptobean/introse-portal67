package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/academics"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/notification"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

const testGradesPassword = "grades_test"

func TestSplitStorageAndCancellationProjection(t *testing.T) {
	ctx, pool, dsn := serviceTestDB(t)
	gradesDSN, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid split test database configuration")
	}
	gradesDSN.User = url.UserPassword("portal67_grades", testGradesPassword)
	gradesPool, err := OpenDB(ctx, gradesDSN.String(), routing.Grades)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gradesPool.Close)
	gradesAPI := academics.NewService(academics.NewStore(gradesPool))

	asRole := func(service string, apply func(pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{"portal67_" + service}.Sanitize()); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "SET LOCAL search_path TO "+pgx.Identifier{service}.Sanitize()); err != nil {
				return err
			}
			return apply(tx)
		})
	}
	err = asRole("registration", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "SELECT password_hash FROM identity.users LIMIT 1")
		return err
	})
	var permissionErr *pgconn.PgError
	if !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
		t.Fatalf("registration role could read identity credentials or returned wrong error: %v", err)
	}
	for _, query := range []string{
		"UPDATE request_revisions SET purpose = 'rewritten'",
		"DELETE FROM request_revisions",
		"UPDATE document_request_events SET comment = 'rewritten'",
		"DELETE FROM document_request_events",
		"TRUNCATE document_request_events",
		"UPDATE request_types SET is_active = false",
	} {
		err := asRole("affairs", func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, query)
			return err
		})
		if !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
			t.Fatalf("affairs role ran %q or returned wrong error: %v", query, err)
		}
	}
	for _, query := range []string{"DELETE FROM grade_revisions", "UPDATE grade_revisions SET score = 0", "UPDATE grade_corrections SET reason = 'rewritten'", "DELETE FROM grade_sheet_events"} {
		err := asRole("grades", func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, query)
			return err
		})
		if !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
			t.Fatalf("grades role ran %q or returned wrong error: %v", query, err)
		}
	}
	for _, query := range []string{
		"SELECT password_hash FROM identity.users LIMIT 1",
		"SELECT 1 FROM academic.sections LIMIT 1",
		"SELECT 1 FROM academic.outbox LIMIT 1",
		"SELECT 1 FROM registration.enrollments LIMIT 1",
	} {
		_, err := gradesPool.Exec(ctx, query)
		if !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
			t.Fatalf("grades role ran %q or returned wrong error: %v", query, err)
		}
	}
	err = asRole("academic", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "SELECT 1 FROM grades.grade_revisions LIMIT 1")
		return err
	})
	if !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
		t.Fatalf("academic role could read grade history or returned wrong error: %v", err)
	}
	var moved bool
	if err := pool.QueryRow(ctx, `
		SELECT to_regclass('academic.grades') IS NULL AND to_regclass('academic.grade_revisions') IS NULL
			AND to_regclass('academic.grade_bands') IS NULL AND to_regclass('academic.grading_scales') IS NULL
			AND (SELECT count(*) FROM grades.grade_bands) > 0
			AND (SELECT count(*) FROM grades.enrollments) = (SELECT count(*) FROM academic.enrollments)`).Scan(&moved); err != nil || !moved {
		t.Fatalf("gradebook moved to the grades schema = %t, err = %v", moved, err)
	}
	var foreignKeys int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM pg_constraint con
		JOIN pg_class own ON own.oid = con.conrelid
		JOIN pg_class ref ON ref.oid = con.confrelid
		WHERE con.contype = 'f' AND own.relnamespace <> 'public'::regnamespace
			AND own.relnamespace <> ref.relnamespace`).Scan(&foreignKeys); err != nil || foreignKeys != 0 {
		t.Fatalf("cross-schema foreign keys = %d, err = %v", foreignKeys, err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE registration.terms SET registration_opens_at = now() - interval '1 day',
			registration_closes_at = now() + interval '1 day', grading_closes_at = now() + interval '2 days';
		INSERT INTO registration.registration_windows (term_id, program_track, cohort_year, opens_at, closes_at, drop_deadline, status)
		SELECT id, 'STANDARD', 2024, registration_opens_at, registration_closes_at, registration_closes_at, 'OPEN'
		FROM registration.terms ON CONFLICT (term_id, program_track, cohort_year) DO UPDATE SET
			opens_at = excluded.opens_at, closes_at = excluded.closes_at, drop_deadline = excluded.drop_deadline;
		UPDATE grades.terms SET grading_closes_at = greatest(grading_closes_at, now() + interval '2 days')
		WHERE id = (SELECT term_id FROM grades.sections WHERE id = 9);
		UPDATE academic.sections SET capacity = capacity + 1 WHERE id = 9`); err != nil {
		t.Fatal(err)
	}
	catalog := loadEvent(t, ctx, pool, "academic", "academic.section.upserted")
	for _, service := range []string{"registration", "grades"} {
		if err := asRole(service, func(tx pgx.Tx) error {
			return projections.For(service)["academic"](ctx, tx, catalog)
		}); err != nil {
			t.Fatal(err)
		}
	}
	var synced bool
	if err := pool.QueryRow(ctx, `
		SELECT a.capacity = r.capacity AND a.capacity = g.capacity AND a.version = g.version
		FROM academic.sections a
		JOIN registration.section_seats r ON r.section_id = a.id
		JOIN grades.sections g ON g.id = a.id WHERE a.id = 9`).Scan(&synced); err != nil || !synced {
		t.Fatalf("catalog capacity synced = %t, err = %v", synced, err)
	}

	dbConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid integration database configuration")
	}
	dbConfig.ConnConfig.RuntimeParams["role"] = "portal67_registration"
	dbConfig.ConnConfig.RuntimeParams["search_path"] = "registration"
	registration, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(registration.Close)
	api := academics.NewService(academics.NewRegistrationStore(registration))
	op, err := api.Register(ctx, 1, 9, "split-1")
	if err != nil || op.Enrollment == nil {
		t.Fatalf("registration = %+v, err = %v", op, err)
	}
	enrollment := op.Enrollment
	// Same program and open window, but only student 1 holds this seat.
	denial := domainRequest(t, ctx, dsn, routing.Registration)(2, "STUDENT", "DELETE", "/api/registration/sections/9", "", 403)
	if !strings.Contains(denial, `"code":"FORBIDDEN"`) || !strings.Contains(denial, "Insufficient permissions") {
		t.Fatal(denial)
	}
	applyRoster := func(kind string) {
		t.Helper()
		event := loadEvent(t, ctx, pool, "registration", kind)
		for _, service := range []string{"academic", "grades"} {
			if err := asRole(service, func(tx pgx.Tx) error {
				return projections.For(service)["registration"](ctx, tx, event)
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	applyRoster("registration.enrollment.created")
	if _, err := api.Drop(ctx, 1, 9); err != nil {
		t.Fatal(err)
	}
	// Reverse order: cancellation won but Grades still has the old roster.
	if _, err := pool.Exec(ctx, "INSERT INTO grades.grades(enrollment_id,enrollment_version,score,graded_by) VALUES ($1,1,8,3)", enrollment.ID); err == nil || !strings.Contains(err.Error(), "P6702") {
		t.Fatalf("publication with a stale roster: %v", err)
	}
	applyRoster("registration.enrollment.cancelled")
	rejoined, err := api.Register(ctx, 1, 9, "split-rejoin")
	if err != nil || rejoined.Enrollment == nil || rejoined.Enrollment.ID != enrollment.ID ||
		rejoined.Enrollment.PublicID == nil || enrollment.PublicID == nil || *rejoined.Enrollment.PublicID != *enrollment.PublicID {
		t.Fatalf("re-registration changed identity: %+v, %v", rejoined, err)
	}
	applyRoster("registration.enrollment.created")
	// Late replay must not cancel the new enrollment or alter its start time.
	applyRoster("registration.enrollment.cancelled")
	var consistent bool
	if err := pool.QueryRow(ctx, `
		SELECT r.version = 3 AND r.status = 'enrolled' AND r.cancelled_at IS NULL
			AND g.version = r.version AND g.registered_at = r.registered_at AND g.status = r.status
			AND a.version = r.version AND a.registered_at = r.registered_at AND a.status = r.status
			AND (SELECT count(*) FROM registration.enrollments WHERE student_id = 1 AND section_id = 9) = 1
			AND (SELECT active_count FROM registration.section_seats WHERE section_id = 9) = 1
		FROM registration.enrollments r JOIN grades.enrollments g USING (id)
		JOIN academic.enrollments a USING (id) WHERE r.id = $1`, enrollment.ID).Scan(&consistent); err != nil || !consistent {
		t.Fatalf("re-registration projections and seat count = %v, %v", consistent, err)
	}
	var lecturerID int64
	if err := pool.QueryRow(ctx, "SELECT lecturer_id FROM grades.sections WHERE id = 9").Scan(&lecturerID); err != nil {
		t.Fatal(err)
	}
	for _, score := range []float64{7, 8, 8} {
		roster, err := gradesAPI.SaveGrades(ctx, lecturerID, 9, []academics.GradeInput{{EnrollmentID: enrollment.ID, Score: score}})
		if err != nil || len(roster) != 1 || roster[0].Score == nil || *roster[0].Score != score {
			t.Fatalf("save score %g returned roster %+v, err = %v", score, roster, err)
		}
	}
	history, err := gradesAPI.GradeHistory(ctx, lecturerID, 9)
	if err != nil || len(history) != 2 || history[0].Score != 7 || history[1].Score != 8 {
		t.Fatalf("grade history = %+v, err = %v", history, err)
	}
	if history[1].PreviousScore == nil || *history[1].PreviousScore != 7 || history[1].Component == nil || *history[1].Component != "Total" {
		t.Fatalf("missing component history: %+v", history)
	}
	var reviewer int64
	if err := pool.QueryRow(ctx, "SELECT id FROM grades.users WHERE role = 'ACADEMIC_STAFF' LIMIT 1").Scan(&reviewer); err != nil {
		t.Fatal(err)
	}
	sheet, err := gradesAPI.GradeSheet(ctx, lecturerID, 9, false)
	if err != nil || sheet.Status != "DRAFT" || sheet.Version != 3 {
		t.Fatalf("legacy draft = %+v, %v", sheet, err)
	}
	var published bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT FROM grades.grades WHERE enrollment_id = $1)", enrollment.ID).Scan(&published); err != nil || published {
		t.Fatalf("draft reached official grades: %v, %v", published, err)
	}
	version, err := gradesAPI.SubmitGradeSheet(ctx, lecturerID, 9, sheet.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gradesAPI.ReviewGradeSheet(ctx, reviewer, 9, version, true, ""); err != nil {
		t.Fatal(err)
	}
	results, err := gradesAPI.Results(ctx, 1)
	if err != nil || results.CumulativeGPA == nil {
		t.Fatalf("student results = %+v, err = %v", results, err)
	}
	if err := queueReady(gradesPool)(ctx); err != nil {
		t.Fatal(err)
	}
	// TC-17: even before the grade reaches registration, publication wins.
	if _, err := api.Drop(ctx, 1, 9); !errors.Is(err, academics.ErrAlreadyGraded) {
		t.Fatalf("drop before grade projection: %v", err)
	}
	var intact bool
	if err := pool.QueryRow(ctx, "SELECT published AND e.status='enrolled' FROM portal67_events.active_attempts a JOIN registration.enrollments e ON e.id=a.enrollment_id WHERE e.id=$1", enrollment.ID).Scan(&intact); err != nil || !intact {
		t.Fatalf("published attempt changed: %v", err)
	}
	// Reconstruct an inconsistent pre-upgrade fixture as admin to retain
	// coverage for the orphan and replay recovery paths below.
	if _, err := pool.Exec(ctx, "UPDATE portal67_events.active_attempts SET published=false WHERE enrollment_id=$1", enrollment.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Drop(ctx, 1, 9); err != nil {
		t.Fatal(err)
	}
	applyRoster("registration.enrollment.cancelled")
	orphan := loadEvent(t, ctx, pool, "grades", "grades.grade.orphaned")
	if orphan.Aggregate.ID != strconv.FormatInt(enrollment.ID, 10) {
		t.Fatalf("orphan event refers to %s", orphan.Aggregate.ID)
	}
	for range 2 {
		if err := asRole("notification", func(tx pgx.Tx) error { return notification.Project(ctx, tx, orphan) }); err != nil {
			t.Fatal(err)
		}
	}
	var alerts int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM notification.notifications
		WHERE event_id = $1 AND recipient_id = 5`, orphan.ID.String()).Scan(&alerts); err != nil || alerts != 1 {
		t.Fatalf("staff alerts = %d, err = %v", alerts, err)
	}
	// A delayed grade from the previous attempt must not become official
	// again, count toward GPA or block a drop on the new attempt.
	again, err := api.Register(ctx, 1, 9, "after-orphan")
	if err != nil || again.Enrollment == nil || again.Enrollment.ID != enrollment.ID {
		t.Fatalf("rejoin after delayed grade: %+v, %v", again, err)
	}
	applyRoster("registration.enrollment.created")
	lateGrade := loadEvent(t, ctx, pool, "grades", "grades.grade.recorded")
	if err := asRole("registration", func(tx pgx.Tx) error {
		return projections.For("registration")["grades"](ctx, tx, lateGrade)
	}); err != nil {
		t.Fatal(err)
	}
	after, err := gradesAPI.Results(ctx, 1)
	if err != nil || after.EarnedCredits != results.EarnedCredits-int(enrollment.Course.Credits) {
		t.Fatalf("old grade affected earned credits: before %+v, after %+v, %v", results, after, err)
	}
	if _, err := api.Drop(ctx, 1, 9); err != nil {
		t.Fatalf("old grade blocked new drop: %v", err)
	}
	applyRoster("registration.enrollment.cancelled")
	var active int
	if err := pool.QueryRow(ctx, "SELECT active_count FROM registration.section_seats WHERE section_id = 9").Scan(&active); err != nil || active != 0 {
		t.Fatalf("held seats = %d, err = %v", active, err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO registration.users (id, full_name, email, role, is_active, version, program_track, cohort_year)
		SELECT id, 'Parallel Student', 'parallel' || id || '@example.test', 'STUDENT', true, 1, 'STANDARD', 2024
		FROM generate_series(100, 111) id`); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Register(ctx, 100, 9, "split-100"); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Register(ctx, 101, 9, "split-101"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE academic.sections SET capacity = 1 WHERE id = 9"); err != nil {
		t.Fatal(err)
	}
	reduced := loadEvent(t, ctx, pool, "academic", "academic.section.upserted")
	if err := asRole("registration", func(tx pgx.Tx) error {
		return projections.For("registration")["academic"](ctx, tx, reduced)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Register(ctx, 102, 9, "split-102"); !errors.Is(err, academics.ErrSectionFull) {
		t.Fatalf("registration during capacity reduction = %v, want ErrSectionFull", err)
	}
	if _, err := api.Drop(ctx, 100, 9); err != nil {
		t.Fatal(err)
	}
	var capacity int
	var pending *int
	if err := pool.QueryRow(ctx, "SELECT capacity, pending_capacity FROM registration.section_seats WHERE section_id = 9").Scan(&capacity, &pending); err != nil ||
		capacity != 1 || pending != nil {
		t.Fatalf("capacity after cancellation = %d pending = %v err = %v", capacity, pending, err)
	}
	if _, err := api.Drop(ctx, 101, 9); err != nil {
		t.Fatal(err)
	}
	type registrationResult struct {
		student    int64
		enrollment academics.Enrollment
		err        error
	}
	start := make(chan struct{})
	completed := make(chan registrationResult, 12)
	for student := int64(100); student <= 111; student++ {
		go func() {
			<-start
			op, err := api.Register(ctx, student, 9, "split-race")
			var enrollment academics.Enrollment
			if op.Enrollment != nil {
				enrollment = *op.Enrollment
			}
			completed <- registrationResult{student, enrollment, err}
		}()
	}
	close(start)
	var winner registrationResult
	for range 12 {
		result := <-completed
		if result.err == nil {
			if winner.student != 0 {
				t.Error("more than one registration won the final seat")
			}
			winner = result
		} else if !errors.Is(result.err, academics.ErrSectionFull) {
			t.Errorf("registration returned %v, want ErrSectionFull", result.err)
		}
	}
	if winner.student == 0 {
		t.Fatal("nobody won the final seat")
	}
	for _, schema := range []string{"academic", "grades"} {
		query := "INSERT INTO " + pgx.Identifier{schema, "users"}.Sanitize() + " SELECT * FROM registration.users WHERE id = $1"
		if _, err := pool.Exec(ctx, query, winner.student); err != nil {
			t.Fatal(err)
		}
	}
	applyRoster("registration.enrollment.created")
	if _, err := gradesAPI.SaveGrades(ctx, lecturerID, 9, []academics.GradeInput{{EnrollmentID: winner.enrollment.ID, Score: 8}}); !errors.Is(err, academics.ErrGradeSheetFinalized) {
		t.Fatalf("legacy edit after finalization: %v", err)
	}
	// Inject an official grade as a projection fixture. The section was
	// already finalized before this deliberately delayed enrollment arrived.
	if _, err := pool.Exec(ctx, "INSERT INTO grades.grades (enrollment_id, enrollment_version, score, graded_by) SELECT id, version, 8, $2 FROM grades.enrollments WHERE id = $1", winner.enrollment.ID, reviewer); err != nil {
		t.Fatal(err)
	}
	grade := loadEvent(t, ctx, pool, "grades", "grades.grade.recorded")
	if err := asRole("registration", func(tx pgx.Tx) error {
		return projections.For("registration")["grades"](ctx, tx, grade)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Drop(ctx, winner.student, 9); !errors.Is(err, academics.ErrAlreadyGraded) {
		t.Fatalf("cancelling a projected graded enrollment = %v, want ErrAlreadyGraded", err)
	}
	if err := Republish(ctx, gradesPool, routing.Grades); err != nil {
		t.Fatal(err)
	}
	if snapshot := loadEvent(t, ctx, pool, "grades", "grades.grade.snapshot"); snapshot.Producer != "grades-service" {
		t.Fatalf("grade snapshot producer = %q", snapshot.Producer)
	}

	if _, err := pool.Exec(ctx, `
		UPDATE identity.users SET is_active = false WHERE id = 2;
		UPDATE academic.exams SET label = label || ' revised' WHERE id = (SELECT min(id) FROM academic.exams);
		WITH request AS (
			INSERT INTO affairs.document_requests (student_id, request_type, purpose)
			VALUES (1, 'OFFICIAL_TRANSCRIPT', 'Contract check') RETURNING id
		), submitted AS (
			INSERT INTO affairs.document_request_events (document_request_id, actor_id, to_status)
			SELECT id, 1, 'SUBMITTED' FROM request
		)
		INSERT INTO affairs.document_request_events (document_request_id, actor_id, from_status, to_status)
		SELECT id, 5, 'SUBMITTED', 'UNDER_REVIEW' FROM request;
		INSERT INTO affairs.tuition_charges (student_id, term_id, description, amount_vnd, created_by)
		VALUES (1, 1, 'Contract fixture', 10000, 5);
		WITH payment AS (
			INSERT INTO affairs.tuition_payments (student_id, term_id, amount_vnd, recorded_by, updated_by)
			VALUES (1, 1, 1000, 5, 5) RETURNING id, amount_vnd, status, paid_at
		)
		INSERT INTO affairs.tuition_payment_events (payment_id, actor_id, action, amount_vnd, status, paid_at)
		SELECT id, 5, 'recorded', amount_vnd, status, paid_at FROM payment`); err != nil {
		t.Fatal(err)
	}
	checkEventContracts(t, ctx, pool, "identity", "academic", "grades", "registration", "affairs")
}

func serviceTestDB(t *testing.T) (context.Context, *pgxpool.Pool, string) {
	t.Helper()
	return serviceTestDBFrom(t, "../../db")
}

// serviceTestDBFrom creates a database migrated with the migrations in dir.
func serviceTestDBFrom(t *testing.T, dir string) (context.Context, *pgxpool.Pool, string) {
	t.Helper()
	raw := os.Getenv("PORTAL67_SPLIT_TEST_ADMIN_URL")
	if raw == "" {
		t.Skip("set PORTAL67_SPLIT_TEST_ADMIN_URL to test the split on an isolated PostgreSQL cluster")
	}
	dsn, err := url.Parse(raw)
	if err != nil || dsn.Host == "" {
		t.Fatal("invalid split test database configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	admin, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal("could not connect to the split test cluster")
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "p67_test_" + uuid.New().String()
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, done := context.WithTimeout(context.Background(), 15*time.Second)
		defer done()
		if _, err := admin.Exec(cleanup, "DROP DATABASE "+quoted+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	dsn.Path = "/" + name
	gradesDSN := *dsn
	gradesDSN.User = url.UserPassword("portal67_grades", testGradesPassword)
	if err := Migrate(ctx, dsn.String(), dir, true, map[string]string{routing.Grades: gradesDSN.String()}); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool, dsn.String()
}

func loadEvent(t *testing.T, ctx context.Context, pool *pgxpool.Pool, schema, kind string) events.Event {
	t.Helper()
	var data []byte
	query := "SELECT payload FROM " + pgx.Identifier{schema, "outbox"}.Sanitize() + " WHERE type = $1 ORDER BY seq DESC LIMIT 1"
	if err := pool.QueryRow(ctx, query, kind).Scan(&data); err != nil {
		t.Fatal(err)
	}
	var event events.Event
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	return event
}
