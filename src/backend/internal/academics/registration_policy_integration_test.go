package academics

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func TestScopedRegistrationPolicy(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	standardSection, students := seedRegistrationSection(t, ctx, pool, 3)
	var termID, projectSection, reviewer int64
	if err := pool.QueryRow(ctx, "SELECT term_id FROM sections WHERE id = $1", standardSection).Scan(&termID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE users SET program_track = CASE WHEN id = $1 THEN 'STANDARD' ELSE 'PROJECT_BASED' END,
			cohort_year = CASE WHEN id = $2 THEN 2025 ELSE 2024 END WHERE id = ANY($3)`,
		students[0], students[2], students); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO sections (course_id, term_id, lecturer_id, section_code, capacity, program_track)
		SELECT course_id, term_id, lecturer_id, 'PROJECT', 2, 'PROJECT_BASED' FROM sections WHERE id = $1
		RETURNING id`, standardSection).Scan(&projectSection); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, institutional_id, password_hash, full_name, date_of_birth, role)
		VALUES ('reviewer@example.test', 'NV9007', 'unused', 'Reviewer', '1990-01-01', 'ACADEMIC_STAFF')
		RETURNING id`).Scan(&reviewer); err != nil {
		t.Fatal(err)
	}
	store := NewStore(pool)
	svc := NewService(store)
	for i, sectionID := range []int64{standardSection, projectSection} {
		sections, err := svc.Sections(ctx, SectionFilter{}, students[i])
		if err != nil || len(sections) != 1 || sections[0].ID != sectionID {
			t.Fatalf("track catalog = %+v, %v; want section %d", sections, err, sectionID)
		}
	}
	draft := PlannerDraft{TermID: termID, Name: "Trial", SectionIDs: []string{strconv.FormatInt(standardSection, 10)}}
	saved, err := store.savePlannerDraft(ctx, students[0], draft, []int64{standardSection})
	if err != nil || saved.PublicID == "" {
		t.Fatalf("save planner draft = %+v, %v", saved, err)
	}
	if _, err := store.savePlannerDraft(ctx, students[0], draft, []int64{projectSection}); !errors.Is(err, errPlannerSections) {
		t.Fatalf("accepted another track in the planner: %v", err)
	}
	if drafts, err := store.plannerDrafts(ctx, students[0], &termID); err != nil || len(drafts) != 1 ||
		len(drafts[0].SectionIDs) != 1 || drafts[0].SectionIDs[0] != draft.SectionIDs[0] {
		t.Fatalf("planner lost a draft after invalid replacement: %+v, %v", drafts, err)
	}
	if drafts, err := store.plannerDrafts(ctx, students[1], nil); err != nil || len(drafts) != 0 {
		t.Fatalf("planner exposed another student's draft: %+v, %v", drafts, err)
	}
	var operations int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM operations").Scan(&operations); err != nil || operations != 0 {
		t.Fatalf("planner created %d operations, %v", operations, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM registration_windows"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(ctx, students[0], standardSection, "missing-window"); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("unconfigured term allowed registration: %v", err)
	}
	now := time.Now().Add(time.Minute)
	svc.now = func() time.Time { return now }
	for _, track := range []string{"STANDARD", "PROJECT_BASED"} {
		if err := store.setRegistrationWindow(ctx, reviewer, RegistrationWindow{
			TermID: termID, Track: track, Cohort: 2024, OpensAt: now.Add(-time.Hour),
			ClosesAt: now.Add(time.Hour), DropDeadline: now.Add(30 * time.Minute), Status: "OPEN",
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.PreviewRegistration(ctx, students[2], projectSection); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("preview outside cohort = %v", err)
	}
	if _, err := svc.Register(ctx, students[0], projectSection, "wrong-track"); !errors.Is(err, ErrTrackRestricted) {
		t.Fatalf("Standard to Project-Based = %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE sections SET is_cross_enrollment_allowed = true WHERE id = $1", standardSection); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(ctx, students[1], standardSection, "needs-petition"); !errors.Is(err, ErrPetitionRequired) {
		t.Fatalf("registration without an approved petition = %v", err)
	}
	if _, err := store.submitPetition(ctx, students[1], standardSection, "Needed for my academic plan"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.reviewPetition(ctx, reviewer, students[1], standardSection, "APPROVED"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.reviewPetition(ctx, reviewer, students[1], standardSection, "REJECTED"); !errors.Is(err, ErrPetitionReviewed) {
		t.Fatalf("rewrote approved petition: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE courses SET has_lab = true WHERE id = (SELECT course_id FROM sections WHERE id = $1)", standardSection); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PreviewRegistration(ctx, students[1], standardSection); !errors.Is(err, ErrIncompleteBundle) {
		t.Fatalf("preview with missing lab = %v", err)
	}
	if _, err := pool.Exec(ctx, `
		WITH room AS (
			INSERT INTO classrooms (room_code, building, campus, room_capacity, room_type)
			VALUES ('LAB1', 'LAB', 'CS1_NV_CU', 25, 'COMPUTER_LAB') RETURNING id
		)
		INSERT INTO section_schedules (section_id, classroom_id, session_type, day_of_week, start_period, end_period)
		SELECT $1, id, v.session_type, v.day, 1, 2 FROM room
			CROSS JOIN (VALUES ('THEORY', 2), ('PRACTICE', 3)) AS v (session_type, day)`, standardSection); err != nil {
		t.Fatal(err)
	}
	if p, err := svc.PreviewRegistration(ctx, students[1], standardSection); err != nil || !p.Eligible {
		t.Fatalf("preview with approved petition and full bundle = %+v, %v", p, err)
	}
	if op, err := svc.Register(ctx, students[1], standardSection, "approved"); err != nil || op.Status != OperationCommitted {
		t.Fatalf("registration with approved petition = %+v, %v", op, err)
	}
	if timetable, err := svc.Timetable(ctx, students[1], &termID); err != nil || len(timetable) != 2 {
		t.Fatalf("bundled timetable = %+v, %v", timetable, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE registration_windows SET status = 'SUSPENDED'"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Drop(ctx, students[1], standardSection); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("suspended window allowed drop: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE registration_windows SET status = 'OPEN'"); err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return now.Add(30 * time.Minute) }
	if _, err := svc.Drop(ctx, students[1], standardSection); !errors.Is(err, ErrRegistrationClosed) {
		t.Fatalf("dropped at the exclusive drop deadline: %v", err)
	}
}
