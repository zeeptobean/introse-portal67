package academics

import (
	"errors"
	"testing"
)

// TestTeachingAssignments covers PA3 academic.section_lecturers: a section has
// one primary lecturer plus co-lecturers and teaching assistants, and only
// the primary lecturer and co-lecturers may enter grades.
func TestTeachingAssignments(t *testing.T) {
	ctx, pool := registrationTestDB(t)

	var primaryID, coID, taID, studentID int64
	for _, u := range []struct {
		id   *int64
		code string
		role string
	}{
		{&primaryID, "GV8001", "LECTURER"},
		{&coID, "GV8002", "LECTURER"},
		{&taID, "GV8003", "LECTURER"},
		{&studentID, "24128801", "STUDENT"},
	} {
		if err := pool.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
			VALUES (lower($1) || '@example.test', 'unused', $1, 'User ' || $1, '1990-01-01', $2)
			RETURNING id`, u.code, u.role).Scan(u.id); err != nil {
			t.Fatal(err)
		}
	}
	var sectionID, enrollmentID int64
	if err := pool.QueryRow(ctx, `
		WITH scale AS (
			INSERT INTO grading_scales (name) VALUES ('Teaching scale') RETURNING id
		), band AS (
			INSERT INTO grade_bands (grading_scale_id, lower_bound, letter_grade, grade_points)
			SELECT id, 0, 'F', 0 FROM scale
		), term AS (
			INSERT INTO terms (code, name, starts_on, ends_on, grading_scale_id,
				registration_opens_at, registration_closes_at, grading_closes_at)
			SELECT 'TT', 'Teaching term', current_date, current_date + 60, id,
				now() - interval '1 day', now() + interval '1 day', now() + interval '60 days' FROM scale
			RETURNING id
		), course AS (
			INSERT INTO courses (code, name, credits) VALUES ('TC1', 'Teaching course', 3) RETURNING id
		)
		INSERT INTO sections (course_id, term_id, lecturer_id, section_code, capacity)
		SELECT course.id, term.id, $1, '01', 10 FROM course, term RETURNING id`, primaryID).Scan(&sectionID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO enrollments (student_id, section_id) VALUES ($1, $2) RETURNING id`,
		studentID, sectionID).Scan(&enrollmentID); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewStore(pool))

	// A new section's lecturer becomes its PRIMARY assignment.
	staff, err := svc.SectionLecturers(ctx, sectionID)
	if err != nil || len(staff) != 1 || staff[0].ID != primaryID || staff[0].Role != TeachingPrimary {
		t.Fatalf("SectionLecturers(new section) = (%+v, %v), want the primary lecturer", staff, err)
	}

	for name, input := range map[string][]LecturerAssignment{
		"empty":         nil,
		"no primary":    {{coID, TeachingCoLecturer}},
		"two primaries": {{primaryID, TeachingPrimary}, {coID, TeachingPrimary}},
		"duplicate":     {{primaryID, TeachingPrimary}, {primaryID, TeachingAssistant}},
		"unknown role":  {{primaryID, TeachingPrimary}, {coID, TeachingRole("ASSISTANT")}},
		"missing id":    {{0, TeachingPrimary}},
		"student":       {{primaryID, TeachingPrimary}, {studentID, TeachingAssistant}},
		"unknown user":  {{primaryID, TeachingPrimary}, {999999, TeachingAssistant}},
	} {
		if _, err := svc.AssignLecturers(ctx, sectionID, input); !errors.As(err, new(*AssignmentError)) {
			t.Errorf("AssignLecturers(%s) error = %v, want *AssignmentError", name, err)
		}
	}
	if _, err := svc.AssignLecturers(ctx, 999999, []LecturerAssignment{{primaryID, TeachingPrimary}}); !errors.Is(err, ErrSectionNotFound) {
		t.Fatalf("AssignLecturers(missing section) error = %v, want ErrSectionNotFound", err)
	}

	staff, err = svc.AssignLecturers(ctx, sectionID, []LecturerAssignment{
		{taID, TeachingAssistant}, {primaryID, TeachingPrimary}, {coID, TeachingCoLecturer},
	})
	if err != nil || len(staff) != 3 || staff[0].Role != TeachingPrimary || staff[1].Role != TeachingCoLecturer ||
		staff[2].Role != TeachingAssistant || staff[2].ID != taID {
		t.Fatalf("AssignLecturers() = (%+v, %v), want primary, co-lecturer and TA in that order", staff, err)
	}

	sections, err := svc.LecturerSections(ctx, taID)
	if err != nil || len(sections) != 1 || sections[0].TeachingRole == nil || *sections[0].TeachingRole != TeachingAssistant {
		t.Fatalf("LecturerSections(TA) = (%+v, %v), want the section as TA", sections, err)
	}
	if sections, err := svc.Sections(ctx, SectionFilter{}, studentID); err != nil || len(sections) != 1 || sections[0].TeachingRole != nil {
		t.Fatalf("Sections(student) = (%+v, %v), want no teaching role", sections, err)
	}

	// Every assignment may read the roster; teaching assistants may not grade.
	if _, err := svc.Roster(ctx, taID, sectionID); err != nil {
		t.Fatalf("Roster(TA) error = %v", err)
	}
	if _, err := svc.GradeHistory(ctx, taID, sectionID); err != nil {
		t.Fatalf("GradeHistory(TA) error = %v", err)
	}
	grade := []GradeInput{{EnrollmentID: enrollmentID, Score: 7.5}}
	if _, err := svc.SaveGrades(ctx, taID, sectionID, grade); !errors.Is(err, ErrGradingNotAllowed) {
		t.Fatalf("SaveGrades(TA) error = %v, want ErrGradingNotAllowed", err)
	}
	if _, err := svc.SaveGrades(ctx, coID, sectionID, grade); err != nil {
		t.Fatalf("SaveGrades(co-lecturer) error = %v", err)
	}

	// Moving the primary role updates the section's lecturer. Lecturers left
	// out lose access.
	staff, err = svc.AssignLecturers(ctx, sectionID, []LecturerAssignment{
		{coID, TeachingPrimary}, {primaryID, TeachingAssistant},
	})
	if err != nil || len(staff) != 2 || staff[0].ID != coID || staff[1].ID != primaryID || staff[1].Role != TeachingAssistant {
		t.Fatalf("AssignLecturers(new primary) = (%+v, %v)", staff, err)
	}
	var lecturerID int64
	if err := pool.QueryRow(ctx, "SELECT lecturer_id FROM sections WHERE id = $1", sectionID).Scan(&lecturerID); err != nil || lecturerID != coID {
		t.Fatalf("sections.lecturer_id = (%d, %v), want %d", lecturerID, err, coID)
	}
	if _, err := svc.Roster(ctx, taID, sectionID); !errors.Is(err, ErrNotAssigned) {
		t.Fatalf("Roster(removed TA) error = %v, want ErrNotAssigned", err)
	}
	if _, err := svc.SaveGrades(ctx, primaryID, sectionID, grade); !errors.Is(err, ErrGradingNotAllowed) {
		t.Fatalf("SaveGrades(former primary, now TA) error = %v, want ErrGradingNotAllowed", err)
	}

	// Changing sections.lecturer_id directly moves the PRIMARY assignment too.
	if _, err := pool.Exec(ctx, "UPDATE sections SET lecturer_id = $2 WHERE id = $1", sectionID, taID); err != nil {
		t.Fatal(err)
	}
	staff, err = svc.SectionLecturers(ctx, sectionID)
	if err != nil || len(staff) != 2 || staff[0].ID != taID || staff[0].Role != TeachingPrimary {
		t.Fatalf("SectionLecturers(after lecturer_id change) = (%+v, %v), want %d as primary", staff, err, taID)
	}
}
