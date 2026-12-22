package academics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
)

func TestParallelRegistrationDoesNotOverfill(t *testing.T) {
	for _, students := range []int{1, 2, 16, 50} {
		for _, remaining := range []int{0, 1} {
			name := strconv.Itoa(students) + "_requests_" + strconv.Itoa(remaining) + "_free"
			t.Run(name, func(t *testing.T) {
				checkSeatContention(t, students, remaining)
			})
		}
	}
}

func TestRegistrationAtFortySeatLimit(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	section, students := seedRegistrationSection(t, ctx, pool, 41)
	if _, err := pool.Exec(ctx, "UPDATE sections SET capacity = 40 WHERE id = $1", section); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewStore(pool))
	register := func(student int64) error {
		_, err := svc.Register(ctx, student, section, uuid.NewString())
		return err
	}
	for _, student := range students[:39] {
		if err := register(student); err != nil {
			t.Fatal(err)
		}
	}
	if err := register(students[0]); !errors.Is(err, ErrAlreadyEnrolled) {
		t.Fatalf("duplicate with a fresh key at 39/40: %v", err)
	}
	if err := register(students[39]); err != nil {
		t.Fatalf("last free seat: %v", err)
	}
	if err := register(students[40]); !errors.Is(err, ErrSectionFull) {
		t.Fatalf("new student at 40/40: %v", err)
	}
	var active, distinct int
	err := pool.QueryRow(ctx, "SELECT count(*), count(DISTINCT student_id) FROM enrollments WHERE section_id = $1 AND status = 'enrolled'", section).Scan(&active, &distinct)
	if err != nil || active != 40 || distinct != 40 {
		t.Fatalf("active=%d distinct=%d err=%v", active, distinct, err)
	}
}

func checkSeatContention(t *testing.T, students, remaining int) {
	t.Helper()
	ctx, pool := registrationTestDB(t)
	sectionID, studentIDs := seedRegistrationSection(t, ctx, pool, students+1)
	service := NewService(NewStore(pool))
	if remaining == 0 {
		if _, err := service.Register(ctx, studentIDs[students], sectionID, uuid.NewString()); err != nil {
			t.Fatalf("occupy the last seat: %v", err)
		}
	}
	start := make(chan struct{})
	results := make(chan error, students)
	for _, studentID := range studentIDs[:students] {
		go func() {
			<-start
			_, err := service.Register(ctx, studentID, sectionID, uuid.NewString())
			results <- err
		}()
	}
	close(start)

	var successes, full int
	for range students {
		err := <-results
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrSectionFull):
			full++
		default:
			t.Errorf("unexpected registration error: %v", err)
		}
	}
	if successes != remaining || full != students-remaining {
		t.Fatalf("registrations succeeded = %d, section full = %d", successes, full)
	}
	var active int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM enrollments WHERE section_id = $1 AND status = 'enrolled'", sectionID).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatalf("active enrollments = %d, want 1", active)
	}
}

func TestRegistrationOutbox(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	ctx = events.WithTraceID(ctx, "test-registration")
	sectionID, students := seedRegistrationSection(t, ctx, pool, 1)
	studentID := students[0]
	service := NewService(NewStore(pool))

	// Reject the outbox insert to prove the enrollment cannot commit on its own.
	if _, err := pool.Exec(ctx, "ALTER TABLE outbox ADD CONSTRAINT test_publish_failure CHECK (false)"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Register(ctx, studentID, sectionID, uuid.NewString()); err == nil || !strings.Contains(err.Error(), "test_publish_failure") {
		t.Fatalf("expected outbox insert to fail, got %v", err)
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE outbox DROP CONSTRAINT test_publish_failure"); err != nil {
		t.Fatal(err)
	}
	op, err := service.Register(ctx, studentID, sectionID, uuid.NewString())
	if err != nil {
		t.Fatalf("seat was not available after rollback: %v", err)
	}
	if op.Status != OperationCommitted || op.Enrollment == nil {
		t.Fatalf("synchronous registration = %+v, want COMMITTED with its enrollment", op)
	}
	enrollment := op.Enrollment
	if _, err := service.Drop(ctx, studentID, sectionID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Drop(ctx, studentID, sectionID); !errors.Is(err, ErrAlreadyCancelled) {
		t.Fatalf("duplicate drop: %v", err)
	}

	publishErr := errors.New("simulated Redis outage during batch")
	var firstAttempt, secondAttempt []events.Message
	relay := events.NewRelay(pool, publishFunc(func(_ context.Context, messages []events.Message) error {
		if firstAttempt == nil {
			firstAttempt = slices.Clone(messages)
			return publishErr
		}
		secondAttempt = slices.Clone(messages)
		return nil
	}))
	if count, err := relay.Flush(ctx); count != 0 || !errors.Is(err, publishErr) {
		t.Fatalf("failed flush = (%d, %v)", count, err)
	}
	if count, err := relay.Flush(ctx); count != 2 || err != nil {
		t.Fatalf("retry flush = (%d, %v)", count, err)
	}
	if count, err := relay.Flush(ctx); count != 0 || err != nil {
		t.Fatalf("empty flush = (%d, %v)", count, err)
	}
	if !slices.Equal(firstAttempt, secondAttempt) {
		t.Fatal("retry changed the event payload")
	}
	var previousID uuid.UUID
	want := []struct {
		kind   string
		status string
	}{
		{"registration.enrollment.created", StatusEnrolled},
		{"registration.enrollment.cancelled", StatusCancelled},
	}
	if len(secondAttempt) != len(want) {
		t.Fatalf("published events = %d, want %d", len(secondAttempt), len(want))
	}
	for i, message := range secondAttempt {
		var event events.Event
		if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
			t.Fatal(err)
		}
		var state enrollmentState
		if err := json.Unmarshal(event.Data, &state); err != nil {
			t.Fatal(err)
		}
		version := int64(i + 1)
		occurredAt := state.RegisteredAt
		if state.CancelledAt != nil {
			occurredAt = *state.CancelledAt
		}
		if message.Stream != "registration" || message.Type != want[i].kind ||
			event.Type != message.Type || event.SchemaVersion != 1 || event.Producer != "registration-service" ||
			event.ID.Version() != 7 || event.ID == previousID || event.TraceID != "test-registration" ||
			event.Aggregate.Type != "enrollment" || event.Aggregate.ID != strconv.FormatInt(enrollment.ID, 10) ||
			event.Aggregate.Version != version || !event.OccurredAt.Equal(occurredAt) ||
			event.ActorID != studentID || state.ID != enrollment.ID || state.StudentID != studentID ||
			state.SectionID != sectionID || state.Version != version || state.Status != want[i].status ||
			(state.CancelledAt != nil) != (version == 2) || !state.RegisteredAt.Equal(enrollment.RegisteredAt) {
			t.Errorf("unexpected event %s: %s", message.Type, message.Payload)
		}
		previousID = event.ID
	}
}

type publishFunc func(context.Context, []events.Message) error

func (f publishFunc) Publish(ctx context.Context, messages []events.Message) error {
	return f(ctx, messages)
}

func registrationTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	ctx, pool := emptyTestDB(t)
	applyMigrations(t, ctx, pool, func(string) bool { return true })
	return ctx, pool
}

// emptyTestDB connects to a new schema without tables.
func emptyTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("PORTAL67_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PORTAL67_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid integration test database configuration")
	}
	t.Cleanup(admin.Close)
	schema := "portal67_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("drop integration schema: %v", err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid integration test database configuration")
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	config.MaxConns = 20
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}

// applyMigrations applies the legacy migrations whose file name include
// accepts, in order.
func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool, include func(name string) bool) {
	t.Helper()
	migrations, err := filepath.Glob("../../db/migrations/*.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: %v", err)
	}
	for _, path := range migrations {
		if !include(filepath.Base(path)) {
			continue
		}
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(sql), "-- +goose Down")
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func seedRegistrationSection(t *testing.T, ctx context.Context, pool *pgxpool.Pool, students int) (int64, []int64) {
	t.Helper()
	var sectionID int64
	err := pool.QueryRow(ctx, `
		WITH lecturer AS (
			INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
			VALUES ('lecturer@example.test', 'unused', 'GV9000', 'Test Lecturer', '1990-01-01', 'LECTURER') RETURNING id
		), scale AS (
			INSERT INTO grading_scales (name) VALUES ('Test scale') RETURNING id
		), term AS (
			INSERT INTO terms (code, name, starts_on, ends_on, grading_scale_id,
				registration_opens_at, registration_closes_at, grading_closes_at)
			SELECT 'T1', 'Test term', current_date, current_date + 60, id,
				now() - interval '1 day', now() + interval '1 day', now() + interval '60 days' FROM scale RETURNING id
		), course AS (
			INSERT INTO courses (code, name, credits) VALUES ('C1', 'Test course', 3) RETURNING id
		)
		INSERT INTO sections (course_id, term_id, lecturer_id, section_code, capacity)
		SELECT course.id, term.id, lecturer.id, 'S1', 1 FROM course, term, lecturer RETURNING id`).Scan(&sectionID)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, program_track, cohort_year)
		SELECT 'student' || n || '@example.test', 'unused', 'T' || n, 'Test Student', '2005-01-01', 'STUDENT', 'STANDARD', 2024
		FROM generate_series(1, $1::integer) AS n RETURNING id`, students)
	if err != nil {
		t.Fatal(err)
	}
	studentIDs, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	seedStandardWindow(t, ctx, pool)
	return sectionID, studentIDs
}

func seedStandardWindow(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO registration_windows (term_id, program_track, cohort_year, opens_at, closes_at, drop_deadline, status)
		SELECT id, 'STANDARD', 2024, registration_opens_at, registration_closes_at, registration_closes_at, 'OPEN'
		FROM terms`); err != nil {
		t.Fatal(err)
	}
}

func TestAcademicsQueriesAndHandlerLifecycle(t *testing.T) {
	ctx, pool := registrationTestDB(t)

	var lecturerID, studentID, termID, sec1ID, sec2ID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
		VALUES ('acad-lecturer@example.test', 'unused', 'GV9001', 'Acad Lecturer', '1985-01-01', 'LECTURER')
		RETURNING id`).Scan(&lecturerID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, program_track, cohort_year)
		VALUES ('acad-student@example.test', 'unused', '24128001', 'Acad Student', '2006-01-01', 'STUDENT', 'STANDARD', 2024)
		RETURNING id`).Scan(&studentID); err != nil {
		t.Fatal(err)
	}

	var scaleID int64
	if err := pool.QueryRow(ctx, `INSERT INTO grading_scales (name) VALUES ('Acad 10-point') RETURNING id`).Scan(&scaleID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO grade_bands (grading_scale_id, lower_bound, letter_grade, grade_points)
		VALUES ($1, 0.00, 'F', 0.0), ($1, 6.50, 'B', 3.0), ($1, 8.00, 'A', 3.5)`, scaleID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO terms (code, name, starts_on, ends_on, grading_scale_id,
			registration_opens_at, registration_closes_at, grading_closes_at)
		VALUES ('2026-2', 'Semester 2, 2026', '2026-09-07', '2027-01-17', $1,
			now() - interval '1 day', now() + interval '10 days', now() + interval '30 days')
		RETURNING id`, scaleID).Scan(&termID); err != nil {
		t.Fatal(err)
	}

	seedStandardWindow(t, ctx, pool)
	var c1ID, c2ID int64
	if err := pool.QueryRow(ctx, `INSERT INTO courses (code, name, credits) VALUES ('CSC10001', 'Intro Programming', 4) RETURNING id`).Scan(&c1ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO courses (code, name, credits) VALUES ('CSC10002', 'Programming Tech', 4) RETURNING id`).Scan(&c2ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections (course_id, term_id, lecturer_id, section_code, capacity) VALUES ($1, $2, $3, '01', 10) RETURNING id`, c1ID, termID, lecturerID).Scan(&sec1ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections (course_id, term_id, lecturer_id, section_code, capacity) VALUES ($1, $2, $3, '01', 10) RETURNING id`, c2ID, termID, lecturerID).Scan(&sec2ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		WITH room AS (
			INSERT INTO classrooms (room_code, building, campus, room_capacity, room_type) VALUES
				('E101', 'E', 'CS1_NV_CU', 80, 'THEORY'), ('I.41', 'I', 'CS1_NV_CU', 40, 'COMPUTER_LAB')
			RETURNING id, room_code
		)
		INSERT INTO section_schedules (section_id, classroom_id, session_type, day_of_week, start_period, end_period)
		SELECT s.section_id, room.id, s.session_type, 2, s.start_period, s.end_period
		FROM (VALUES ($1::bigint, 'E101', 'THEORY', 1, 3), ($2::bigint, 'I.41', 'PRACTICE', 3, 4))
			AS s (section_id, room_code, session_type, start_period, end_period)
		JOIN room ON room.room_code = s.room_code`, sec1ID, sec2ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO exams (section_id, label, starts_at, ends_at, room) VALUES
			($1, 'Final', '2027-01-05 08:00+07', '2027-01-05 10:00+07', 'E101'),
			($2, 'Final', '2027-01-05 09:00+07', '2027-01-05 11:00+07', 'E102')`, sec1ID, sec2ID); err != nil {
		t.Fatal(err)
	}

	signer, verifier := authntest.Keys(t)
	svc := NewService(NewStore(pool))
	h := NewHandler(svc)
	serveAs := func(role auth.Role, uid int64, fn http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
		r.Header.Set("Authorization", authntest.Bearer(t, signer, uid, string(role)))
		w := httptest.NewRecorder()
		auth.RequireAccessToken(verifier)(fn).ServeHTTP(w, r)
		return w
	}

	if w := serveAs(auth.RoleStudent, studentID, h.ListTerms, httptest.NewRequest(http.MethodGet, "/api/academic/terms", nil)); w.Code != http.StatusOK {
		t.Fatalf("ListTerms status = %d, want 200", w.Code)
	}

	termIDStr := strconv.FormatInt(termID, 10)
	secReq := httptest.NewRequest(http.MethodGet, "/api/registration/sections?term_id="+termIDStr+"&kind=course&q=CSC", nil)
	w := serveAs(auth.RoleStudent, studentID, h.ListSections, secReq)
	if w.Code != http.StatusOK {
		t.Fatalf("ListSections status = %d, want 200", w.Code)
	}
	var sections []Section
	if err := json.Unmarshal(w.Body.Bytes(), &sections); err != nil || len(sections) != 2 {
		t.Fatalf("ListSections = %+v, err = %v", sections, err)
	}
	for _, sec := range sections {
		if len(sec.Schedules) != 1 || sec.Schedules[0].DayOfWeek != 2 || sec.Schedules[0].Classroom.Campus != "CS1_NV_CU" {
			t.Fatalf("section %s schedules = %+v, want one Monday schedule with its classroom", sec.SectionCode, sec.Schedules)
		}
	}

	regBody := `{"section_id":"` + strconv.FormatInt(sec1ID, 10) + `","idempotency_key":"first"}`
	w = serveAs(auth.RoleStudent, studentID, h.Register, httptest.NewRequest(http.MethodPost, "/api/registration/sections/register", bytes.NewBufferString(regBody)))
	if w.Code != http.StatusAccepted || !strings.HasPrefix(w.Header().Get("Location"), "/api/registration/operations/") {
		t.Fatalf("Register status = %d, want 202 with Location (%s)", w.Code, w.Body.String())
	}
	var first Operation
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil || first.Status != OperationCommitted || first.Enrollment == nil {
		t.Fatalf("Register = %+v, err = %v, want COMMITTED", first, err)
	}
	if first.ID == "" || !strings.Contains(w.Body.String(), `"operationId":"`+first.ID+`"`) {
		t.Fatalf("operation aliases disagree: %s", w.Body.String())
	}
	e1 := *first.Enrollment

	// The same idempotency key returns the same operation.
	w = serveAs(auth.RoleStudent, studentID, h.Register, httptest.NewRequest(http.MethodPost, "/api/registration/sections/register", bytes.NewBufferString(regBody)))
	var again Operation
	if err := json.Unmarshal(w.Body.Bytes(), &again); w.Code != http.StatusAccepted || err != nil || again.ID != first.ID {
		t.Fatalf("repeated Register = %d %s, want operation %s", w.Code, w.Body.String(), first.ID)
	}
	opReq := httptest.NewRequest(http.MethodGet, "/api/registration/operations/"+first.ID, nil)
	opReq.SetPathValue("id", first.ID)
	if w := serveAs(auth.RoleStudent, studentID, h.Operation, opReq); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"COMMITTED"`) {
		t.Fatalf("Operation = %d %s, want COMMITTED", w.Code, w.Body.String())
	}

	// Preview and submission both give the advisory without blocking.
	wantConflict := Conflict{CourseCode: "CSC10001", SectionCode: "01", DayOfWeek: 2, StartPeriod: 1, EndPeriod: 3, RoomCode: "E101"}
	preview, err := svc.PreviewRegistration(ctx, studentID, sec2ID)
	if err != nil || !preview.Eligible || preview.Warning == nil || *preview.Warning != WarningConflictDetected ||
		len(preview.Conflicts) != 1 || preview.Conflicts[0] != wantConflict {
		t.Fatalf("overlap preview = %+v, %v", preview, err)
	}
	regBody = `{"section_id":"` + strconv.FormatInt(sec2ID, 10) + `","idempotency_key":"second"}`
	w = serveAs(auth.RoleStudent, studentID, h.Register, httptest.NewRequest(http.MethodPost, "/api/registration/sections/register", bytes.NewBufferString(regBody)))
	var overlapping Operation
	if err := json.Unmarshal(w.Body.Bytes(), &overlapping); w.Code != http.StatusAccepted || err != nil || overlapping.Enrollment == nil {
		t.Fatalf("overlapping Register = %d %s, want 202", w.Code, w.Body.String())
	}
	if overlapping.Warning == nil || *overlapping.Warning != WarningConflictDetected ||
		len(overlapping.Conflicts) != 1 || overlapping.Conflicts[0] != wantConflict {
		t.Fatalf("overlapping Register = %+v, want CONFLICT_DETECTED for CSC10001", overlapping)
	}
	if e1.ID == overlapping.Enrollment.ID {
		t.Fatal("overlapping registration reused the first enrollment")
	}

	if w := serveAs(auth.RoleStudent, studentID, h.Enrollments, httptest.NewRequest(http.MethodGet, "/api/registration/me/enrollments?term_id="+termIDStr, nil)); w.Code != http.StatusOK {
		t.Fatalf("Enrollments status = %d, want 200", w.Code)
	}

	w = serveAs(auth.RoleStudent, studentID, h.Timetable, httptest.NewRequest(http.MethodGet, "/api/registration/me/timetable?term_id="+termIDStr, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Timetable status = %d, want 200", w.Code)
	}
	var timetable []TimetableEntry
	if err := json.Unmarshal(w.Body.Bytes(), &timetable); err != nil || len(timetable) != 2 || len(timetable[0].ConflictsWith) != 1 {
		t.Fatalf("Timetable = %+v, err = %v", timetable, err)
	}

	w = serveAs(auth.RoleStudent, studentID, h.Exams, httptest.NewRequest(http.MethodGet, "/api/registration/me/exams?term_id="+termIDStr, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Exams status = %d, want 200", w.Code)
	}
	var exams []ExamEntry
	if err := json.Unmarshal(w.Body.Bytes(), &exams); err != nil || len(exams) != 2 || len(exams[0].ConflictsWith) != 1 {
		t.Fatalf("Exams = %+v, err = %v", exams, err)
	}

	if w := serveAs(auth.RoleLecturer, lecturerID, h.LecturerSections, httptest.NewRequest(http.MethodGet, "/api/academic/lecturer/sections", nil)); w.Code != http.StatusOK {
		t.Fatalf("LecturerSections status = %d, want 200", w.Code)
	}

	sec1Str := strconv.FormatInt(sec1ID, 10)
	var sectionPublicID string
	if err := pool.QueryRow(ctx, "SELECT public_id::text FROM sections WHERE id = $1", sec1ID).Scan(&sectionPublicID); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/grades/sections/"+sectionPublicID+"/grades", nil)
	r.SetPathValue("id", sectionPublicID)
	if w := serveAs(auth.RoleLecturer, lecturerID, h.Roster, r); w.Code != http.StatusOK {
		t.Fatalf("Roster status = %d, want 200", w.Code)
	}

	if _, err := svc.Roster(ctx, studentID, sec1ID); !errors.Is(err, ErrNotAssigned) {
		t.Fatalf("Roster non-lecturer error = %v, want ErrNotAssigned", err)
	}
	if _, err := svc.Roster(ctx, lecturerID, 999999); !errors.Is(err, ErrSectionNotFound) {
		t.Fatalf("Roster missing section error = %v, want ErrSectionNotFound", err)
	}

	saveGrades := func(entries string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPut, "/api/grades/sections/"+sec1Str+"/grades",
			bytes.NewBufferString(`{"grades":[`+entries+`]}`))
		r.SetPathValue("id", sec1Str)
		return serveAs(auth.RoleLecturer, lecturerID, h.SaveGrades, r)
	}
	entry := `{"enrollment_id":"` + strconv.FormatInt(e1.ID, 10) + `"`
	for _, score := range []string{"0.0", "1e-1", "9.9", "10.0"} {
		if w := saveGrades(entry + `,"score":` + score + "}"); w.Code != http.StatusOK {
			t.Fatalf("SaveGrades(%s) status = %d (%s)", score, w.Code, w.Body.String())
		}
	}
	if e1.PublicID == nil {
		t.Fatal("created enrollment has no public ID")
	}
	if w := saveGrades(`{"enrollment_id":"` + *e1.PublicID + `","score":8.5}`); w.Code != http.StatusOK {
		t.Fatalf("SaveGrades by enrollment UUID status = %d (%s)", w.Code, w.Body.String())
	}
	for _, field := range []string{"", `,"score":null`, `,"score":8.20000001`, `,"score":8.5000000000000000001`,
		`,"score":1e-999999999999999999999`, `,"score":-0.1`, `,"score":10.1`, `,"score":"8.5"`} {
		for _, entries := range []string{`{"enrollment_id":"999999"` + field + "}",
			entry + `,"score":7.0},{"enrollment_id":"999999"` + field + "}"} {
			if w := saveGrades(entries); w.Code != http.StatusBadRequest ||
				!bytes.Contains(w.Body.Bytes(), []byte("score")) {
				t.Fatalf("SaveGrades(%s) status = %d (%s), want score rejection", entries, w.Code, w.Body.String())
			}
		}
	}
	if result, err := svc.Results(ctx, studentID); err != nil || result.CumulativeGPA != nil || result.GradedCredits != 0 || result.EarnedCredits != 0 {
		t.Fatalf("legacy draft was published: %+v, %v", result, err)
	}
	sheet, err := svc.GradeSheet(ctx, lecturerID, sec1ID, false)
	if err != nil || sheet.Status != sheetDraft || len(sheet.Scores) != 1 {
		t.Fatalf("legacy total draft = %+v, %v", sheet, err)
	}
	version, err := svc.SubmitGradeSheet(ctx, lecturerID, sec1ID, sheet.Version)
	if err != nil {
		t.Fatal(err)
	}
	if w := saveGrades(entry + `,"score":9}`); w.Code != http.StatusConflict {
		t.Fatalf("legacy edit of submitted sheet: %d", w.Code)
	}
	var reviewer int64
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, institutional_id, password_hash, full_name, date_of_birth, role)
		VALUES ('review@test.org', 'NV9011', 'unused', 'Staff', '1990-01-01', 'ACADEMIC_STAFF') RETURNING id`).Scan(&reviewer); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReviewGradeSheet(ctx, reviewer, sec1ID, version, true, ""); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"grades", "grade_revisions"} {
		_, err := pool.Exec(ctx, "UPDATE "+table+" SET score = 8.20000001 WHERE enrollment_id = $1", e1.ID)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != table+"_score_increment_check" {
			t.Fatalf("%s accepted or misclassified an over-precise score: %v", table, err)
		}
	}
	history, err := svc.GradeHistory(ctx, lecturerID, sec1ID)
	if err != nil || len(history) != 6 || history[4].Score != 8.5 || history[5].Component != nil || history[5].Score != 8.5 {
		t.Fatalf("grade history after rejection = %+v, err = %v", history, err)
	}

	r = httptest.NewRequest(http.MethodGet, "/api/grades/sections/"+sec1Str+"/grade-history", nil)
	r.SetPathValue("id", sec1Str)
	if w := serveAs(auth.RoleLecturer, lecturerID, h.GradeHistory, r); w.Code != http.StatusOK {
		t.Fatalf("GradeHistory status = %d, want 200", w.Code)
	}

	w = serveAs(auth.RoleStudent, studentID, h.Results, httptest.NewRequest(http.MethodGet, "/api/grades/me/results", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Results status = %d, want 200", w.Code)
	}
	var results Results
	if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil || results.CumulativeGPA == nil || *results.CumulativeGPA != 3.5 || results.EarnedCredits != 4 || results.Terms[0].EarnedCredits != 4 {
		t.Fatalf("Results = %+v, err = %v", results, err)
	}

	sec2Str := strconv.FormatInt(sec2ID, 10)
	r = httptest.NewRequest(http.MethodDelete, "/api/registration/sections/"+sec2Str, nil)
	r.SetPathValue("id", sec2Str)
	if w := serveAs(auth.RoleStudent, studentID, h.Drop, r); w.Code != http.StatusBadRequest {
		t.Fatalf("drop without key returned %d", w.Code)
	}
	r.Header.Set("Idempotency-Key", "drop-"+sec2Str)
	if w := serveAs(auth.RoleStudent, studentID, h.Drop, r); w.Code != http.StatusOK {
		t.Fatalf("Drop ungraded status = %d, want 200", w.Code)
	}

	r = httptest.NewRequest(http.MethodDelete, "/api/registration/sections/"+sec1Str, nil)
	r.Header.Set("Idempotency-Key", "drop-"+sec1Str)
	r.SetPathValue("id", sec1Str)
	if w := serveAs(auth.RoleStudent, studentID, h.Drop, r); w.Code != http.StatusConflict {
		t.Fatalf("Drop graded status = %d, want 409", w.Code)
	}
}

func TestPA5DropReleasesSeatToAnotherStudent(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	section, students := seedRegistrationSection(t, ctx, pool, 2)
	svc := NewService(NewStore(pool))
	register := func(id int64) error {
		_, err := svc.Register(ctx, id, section, uuid.NewString())
		return err
	}
	if err := register(students[0]); err != nil {
		t.Fatal(err)
	}
	if err := register(students[1]); !errors.Is(err, ErrSectionFull) {
		t.Fatalf("expected full section, got %v", err)
	}
	key := uuid.NewString()
	for i := 0; i < 2; i++ {
		if _, err := svc.DropWithKey(ctx, students[0], section, key); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := register(students[1]); err != nil {
				t.Fatal(err)
			}
		}
	}
	var active int
	var owner int64
	err := pool.QueryRow(ctx, "SELECT count(*), min(student_id) FROM enrollments WHERE section_id=$1 AND status='enrolled'", section).Scan(&active, &owner)
	if err != nil || active != 1 || owner != students[1] {
		t.Fatalf("after drop replay: %d seats, owner %d, err %v", active, owner, err)
	}
}

func TestDropKeyAcrossReactivation(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	section, students := seedRegistrationSection(t, ctx, pool, 1)
	svc := NewService(NewStore(pool))
	student := students[0]
	if _, err := svc.Register(ctx, student, section, "join"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DropWithKey(ctx, student, section, " "); !errors.Is(err, ErrIdempotencyKey) {
		t.Fatal(err)
	}
	first, err := svc.DropWithKey(ctx, student, section, "one")
	if err != nil || first.CancelledAt == nil {
		t.Fatalf("initial drop: %+v %v", first, err)
	}
	if _, err := svc.Register(ctx, student, section, "again"); err != nil {
		t.Fatal(err)
	}
	retry, err := svc.DropWithKey(ctx, student, section, "one")
	if err != nil || retry.CancelledAt == nil || !retry.CancelledAt.Equal(*first.CancelledAt) || retry.Status != StatusCancelled {
		t.Fatalf("receipt: %+v %v", retry, err)
	}
	if _, err := svc.DropWithKey(ctx, student, section+1, "one"); !errors.Is(err, ErrIdempotencyReuse) {
		t.Fatalf("reuse: %v", err)
	}
	if _, err := svc.DropWithKey(ctx, student, section, "two"); err != nil {
		t.Fatalf("new attempt lost: %v", err)
	}
	if _, err := svc.DropWithKey(ctx, student, section, "three"); !errors.Is(err, ErrAlreadyCancelled) {
		t.Fatalf("duplicate: %v", err)
	}
}
