package academics

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// TestScheduleMigrationConvertsMeetings upgrades a database with class
// meetings and checks that each becomes a PA3 section schedule in a
// classroom, keeping its id, and that the new tables enforce the PA3 rules.
func TestScheduleMigrationConvertsMeetings(t *testing.T) {
	ctx, pool := emptyTestDB(t)
	const schedules = "00020_section_schedules.sql"
	applyMigrations(t, ctx, pool, func(name string) bool { return name < schedules })
	var sectionID int64
	if err := pool.QueryRow(ctx, `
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
		SELECT course.id, term.id, lecturer.id, 'S1', 45 FROM course, term, lecturer RETURNING id`).Scan(&sectionID); err != nil {
		t.Fatal(err)
	}
	type meeting struct {
		weekday      int
		starts, ends string
		room         *string
	}
	room := func(s string) *string { return &s }
	meetings := []meeting{
		{2, "07:30", "09:10", room("E101")},
		{7, "13:30", "16:30", room("Lab I.41")},
		{1, "09:30", "11:30", nil},
		{3, "12:00", "13:00", room(" E101 ")},
	}
	ids := make([]int64, len(meetings))
	for i, m := range meetings {
		if err := pool.QueryRow(ctx, `
			INSERT INTO class_meetings (section_id, weekday, starts_at, ends_at, room)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, sectionID, m.weekday, m.starts, m.ends, m.room).Scan(&ids[i]); err != nil {
			t.Fatal(err)
		}
	}
	applyMigrations(t, ctx, pool, func(name string) bool { return name >= schedules })

	type schedule struct {
		day, start, end                     int
		session, code, building, campus, rt string
		capacity                            int
	}
	want := []schedule{
		{3, 1, 2, "THEORY", "E101", "E", "CS1_NV_CU", "THEORY", 45},
		{8, 6, 9, "PRACTICE", "Lab I.41", "LAB", "CS1_NV_CU", "COMPUTER_LAB", 45},
		{2, 3, 5, "THEORY", "TBA", "TBA", "CS1_NV_CU", "THEORY", 45},
		// A meeting over lunch takes the first afternoon period.
		{4, 6, 6, "THEORY", "E101", "E", "CS1_NV_CU", "THEORY", 45},
	}
	for i, id := range ids {
		var got schedule
		if err := pool.QueryRow(ctx, `
			SELECT m.day_of_week, m.start_period, m.end_period, m.session_type,
				r.room_code, r.building, r.campus, r.room_type, r.room_capacity
			FROM section_schedules m JOIN classrooms r ON r.id = m.classroom_id
			WHERE m.id = $1 AND m.section_id = $2`, id, sectionID).Scan(&got.day, &got.start, &got.end,
			&got.session, &got.code, &got.building, &got.campus, &got.rt, &got.capacity); err != nil {
			t.Fatalf("schedule for meeting %d: %v", id, err)
		}
		if got != want[i] {
			t.Fatalf("schedule for meeting %d = %+v, want %+v", id, got, want[i])
		}
	}
	var rooms int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM classrooms").Scan(&rooms); err != nil || rooms != 3 {
		t.Fatalf("classrooms = %d, %v; want 3", rooms, err)
	}
	// New schedules continue after the converted ids.
	var next int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO section_schedules (section_id, classroom_id, day_of_week, start_period, end_period)
		SELECT $1, id, 6, 1, 2 FROM classrooms WHERE room_code = 'E101' RETURNING id`, sectionID).Scan(&next); err != nil || next <= ids[len(ids)-1] {
		t.Fatalf("new schedule id = %d, %v; want one after %d", next, err, ids[len(ids)-1])
	}

	for name, query := range map[string]string{
		"day must be 2 to 8":                 "UPDATE section_schedules SET day_of_week = 9",
		"day 1 is not used":                  "UPDATE section_schedules SET day_of_week = 1",
		"periods run from 1 to 12":           "UPDATE section_schedules SET start_period = 0",
		"end period must not precede start":  "UPDATE section_schedules SET start_period = 5, end_period = 4",
		"end period must be at most 12":      "UPDATE section_schedules SET end_period = 13",
		"session must be theory or practice": "UPDATE section_schedules SET session_type = 'SEMINAR'",
		"campus must be a PA3 campus":        "UPDATE classrooms SET campus = 'CS3'",
		"room type must be a PA3 type":       "UPDATE classrooms SET room_type = 'OFFICE'",
		"room capacity must be positive":     "UPDATE classrooms SET room_capacity = 0",
		"a room is unique on its campus":     "INSERT INTO classrooms (room_code, building, campus, room_capacity, room_type) VALUES ('E101', 'E', 'CS1_NV_CU', 1, 'THEORY')",
		"a schedule needs a classroom":       "UPDATE section_schedules SET classroom_id = 999999",
	} {
		var pgErr *pgconn.PgError
		if _, err := pool.Exec(ctx, query); !errors.As(err, &pgErr) || pgErr.Code[:2] != "23" {
			t.Errorf("%s: got %v, want an integrity violation", name, err)
		}
	}
}
