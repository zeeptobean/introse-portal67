package academics

import (
	"errors"
	"testing"
)

func TestGradeSheetLifecycle(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	sectionID, students := seedRegistrationSection(t, ctx, pool, 1)
	var primary, ta, reviewer int64
	if err := pool.QueryRow(ctx, "SELECT lecturer_id FROM sections WHERE id = $1", sectionID).Scan(&primary); err != nil {
		t.Fatal(err)
	}
	for _, actor := range []struct {
		id    *int64
		email string
		code  string
		role  string
	}{
		{&ta, "grade-ta@example.test", "TA009", "LECTURER"},
		{&reviewer, "grade-review@example.test", "NV009", "ACADEMIC_STAFF"},
	} {
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (email, institutional_id, password_hash, full_name, date_of_birth, role)
			VALUES ($1, $2, 'unused', 'Grade actor', '1990-01-01', $3) RETURNING id`, actor.email, actor.code, actor.role).
			Scan(actor.id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, "INSERT INTO section_lecturers (section_id, lecturer_id, role) VALUES ($1, $2, 'TA')", sectionID, ta); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewStore(pool))
	op, err := svc.Register(ctx, students[0], sectionID, "enroll")
	if err != nil || op.Enrollment == nil {
		t.Fatalf("register = %+v, %v", op, err)
	}
	score := ComponentScore{EnrollmentID: op.Enrollment.ID, Component: "Lab", Score: 8.2}
	rubric := []GradeComponent{{Name: "Lab", Weight: 3000}, {Name: "Final", Weight: 6000}}
	version, err := svc.SetGradeRubric(ctx, sectionID, 0, rubric)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitGradeSheet(ctx, ta, sectionID, version); !errors.Is(err, ErrPrimaryOnly) {
		t.Fatalf("TA could submit a sheet: %v", err)
	}
	var validation *GradeInputError
	if _, err := svc.SubmitGradeSheet(ctx, primary, sectionID, version); !errors.As(err, &validation) {
		t.Fatalf("submitted invalid weights: %v", err)
	}
	rubric[1].Weight = 7000
	version, err = svc.SetGradeRubric(ctx, sectionID, version, rubric)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveComponentScores(ctx, ta, sectionID, version,
		[]ComponentScore{score, {EnrollmentID: 999999, Component: "Final", Score: 9}}); !errors.As(err, &validation) {
		t.Fatalf("accepted invalid batch: %v", err)
	}
	if sheet, err := svc.GradeSheet(ctx, primary, sectionID, false); err != nil || len(sheet.Scores) != 0 {
		t.Fatalf("invalid batch mutated draft: %+v, %v", sheet, err)
	}
	version, err = svc.SaveComponentScores(ctx, ta, sectionID, version, []ComponentScore{score})
	if err != nil {
		t.Fatal(err)
	}
	if same, err := svc.SaveComponentScores(ctx, primary, sectionID, version, []ComponentScore{score}); err != nil || same != version {
		t.Fatalf("unchanged score advanced version %d to %d: %v", version, same, err)
	}
	if history, err := svc.GradeHistory(ctx, primary, sectionID); err != nil || len(history) != 1 ||
		history[0].Component == nil || *history[0].Component != "Lab" || history[0].GradedBy.ID != ta || history[0].PreviousScore != nil {
		t.Fatalf("draft audit after rollback and identical retry = %+v, %v", history, err)
	}
	if _, err := svc.SubmitGradeSheet(ctx, primary, sectionID, version); !errors.As(err, &validation) {
		t.Fatalf("submitted with a missing score: %v", err)
	}
	version, err = svc.SaveComponentScores(ctx, primary, sectionID, version,
		[]ComponentScore{{EnrollmentID: score.EnrollmentID, Component: "Final", Score: 9.9}})
	if err != nil {
		t.Fatal(err)
	}
	if items, err := svc.FinalizedComponents(ctx, students[0], sectionID); err != nil || len(items) != 0 {
		t.Fatalf("student saw unpublished components: %+v, %v", items, err)
	}
	if results, err := svc.Results(ctx, students[0]); err != nil || results.CumulativeGPA != nil {
		t.Fatalf("draft changed official GPA: %+v, %v", results, err)
	}
	version, err = svc.SubmitGradeSheet(ctx, primary, sectionID, version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveComponentScores(ctx, ta, sectionID, version, []ComponentScore{score}); !errors.Is(err, ErrGradeSheetConflict) {
		t.Fatalf("submitted sheet accepted draft edits: %v", err)
	}
	review, err := svc.GradeSheet(ctx, reviewer, sectionID, true)
	if err != nil || len(review.Students) == 0 || review.Students[0].FullName == "" {
		t.Fatalf("staff roster: %v", err)
	}
	teaching, err := svc.GradeSheet(ctx, primary, sectionID, false)
	if err != nil || len(teaching.Students) > 0 {
		t.Fatalf("staff-only review details: %v", err)
	}
	version, err = svc.ReviewGradeSheet(ctx, reviewer, sectionID, version, false, "Check the final score")
	if err != nil {
		t.Fatal(err)
	}
	version, err = svc.SubmitGradeSheet(ctx, primary, sectionID, version)
	if err != nil {
		t.Fatal(err)
	}
	version, err = svc.ReviewGradeSheet(ctx, reviewer, sectionID, version, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveGrades(ctx, primary, sectionID, []GradeInput{{EnrollmentID: score.EnrollmentID, Score: 1}}); !errors.Is(err, ErrGradeSheetFinalized) {
		t.Fatalf("legacy write bypassed finalized sheet: %v", err)
	}
	if items, err := svc.FinalizedComponents(ctx, students[0], sectionID); err != nil || len(items) != 2 || items[0].AppealClosesAt != nil {
		t.Fatalf("finalized components = %+v, %v", items, err)
	}
	if _, err := svc.submitGradeAppeal(ctx, students[0], sectionID, score.Component, "Check score"); !errors.Is(err, ErrAppealClosed) {
		t.Fatalf("appeal accepted without an open window: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO appeal_windows (term_id, opens_at, closes_at, status)
		SELECT term_id, now() - interval '1 hour', now() + interval '1 hour', 'OPEN'
		FROM sections WHERE id = $1`, sectionID); err != nil {
		t.Fatal(err)
	}
	if items, err := svc.FinalizedComponents(ctx, students[0], sectionID); err != nil || len(items) != 2 || items[0].AppealClosesAt == nil {
		t.Fatalf("missing open appeal deadline: %v", err)
	}
	appeal, err := svc.submitGradeAppeal(ctx, students[0], sectionID, score.Component, "Check score")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.store.reviewGradeAppeal(ctx, appeal.PublicID, appeal.Version, reviewer, "UNDER_REVIEW", "Evidence received"); err != nil {
		t.Fatal(err)
	}
	if err := svc.store.reviewGradeAppeal(ctx, appeal.PublicID, appeal.Version+1, reviewer, "APPROVED", "Evidence verified"); err != nil {
		t.Fatal(err)
	}
	score.Score = 10
	if _, err := svc.CorrectGrade(ctx, reviewer, sectionID, version, score, "Corrected lab transcription", &appeal.PublicID); err != nil {
		t.Fatal(err)
	}
	if appeals, err := svc.store.listGradeAppeals(ctx, students[0]); err != nil || len(appeals) != 1 || appeals[0].Status != "COMPLETED" {
		t.Fatalf("appeal was not completed by its correction: %+v, %v", appeals, err)
	}
	if history, err := svc.GradeHistory(ctx, primary, sectionID); err != nil || len(history) != 5 ||
		history[2].Component != nil || history[2].Score != 9.4 || history[4].Component != nil || history[4].Score != 9.9 ||
		history[3].PreviousScore == nil || *history[3].PreviousScore != 8.2 || history[3].Score != 10 {
		t.Fatalf("official grade history = %+v, %v", history, err)
	}
	var old, corrected float64
	if err := pool.QueryRow(ctx, "SELECT old_score::float8, new_score::float8 FROM grade_corrections").
		Scan(&old, &corrected); err != nil || old != 8.2 || corrected != 10 {
		t.Fatalf("correction history = %v -> %v, %v", old, corrected, err)
	}
}

func TestReenrollmentStartsWithEmptyDraft(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	sectionID, students := seedRegistrationSection(t, ctx, pool, 1)
	svc := NewService(NewStore(pool))
	var teacher int64
	if err := pool.QueryRow(ctx, "SELECT lecturer_id FROM sections WHERE id = $1", sectionID).Scan(&teacher); err != nil {
		t.Fatal(err)
	}
	first, err := svc.Register(ctx, students[0], sectionID, "initial")
	if err != nil || first.Enrollment == nil {
		t.Fatalf("register = %+v, %v", first, err)
	}
	grades := []GradeInput{{EnrollmentID: first.Enrollment.ID, Score: 8.5}}
	if _, err := svc.SaveGrades(ctx, teacher, sectionID, grades); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Drop(ctx, students[0], sectionID); err != nil {
		t.Fatal(err)
	}
	second, err := svc.Register(ctx, students[0], sectionID, "second")
	if err != nil || second.Enrollment == nil || second.Enrollment.ID != first.Enrollment.ID {
		t.Fatalf("re-register = %+v, %v", second, err)
	}
	sheet, err := svc.GradeSheet(ctx, teacher, sectionID, false)
	if err != nil || len(sheet.Scores) != 0 {
		t.Fatalf("old draft leaked into new attempt: %+v, %v", sheet, err)
	}
	roster, err := svc.Roster(ctx, teacher, sectionID)
	if err != nil || len(roster) != 1 || roster[0].Score != nil {
		t.Fatalf("old total leaked into roster: %+v, %v", roster, err)
	}
	var invalid *GradeInputError
	if _, err := svc.SubmitGradeSheet(ctx, teacher, sectionID, sheet.Version); !errors.As(err, &invalid) {
		t.Fatalf("submitted an old draft: %v", err)
	}
	if _, err := svc.SaveGrades(ctx, teacher, sectionID, grades); err != nil {
		t.Fatal(err)
	}
	history, err := svc.GradeHistory(ctx, teacher, sectionID)
	if err != nil || len(history) != 2 || history[1].PreviousScore != nil {
		t.Fatalf("expected independent audit for each attempt: %+v, %v", history, err)
	}
}
