package service

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

// TestSectionSchedulesAfterSplit upgrades a split database whose academic
// schema still has class meetings. The current meetings become schedules,
// stale public copies do not come back, registration gets the projection,
// and later schedule changes reach it through events.
func TestSectionSchedulesAfterSplit(t *testing.T) {
	before := t.TempDir()
	if err := os.CopyFS(before, os.DirFS("../../db")); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(before, "services", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if filepath.Base(path) >= "00016_section_schedules.sql" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	ctx, pool, dsn := serviceTestDBFrom(t, before)

	// Meetings kept in the split schema after the cutover, and a meeting
	// that public still holds from before it, already converted by legacy
	// migration 00020.
	if _, err := pool.Exec(ctx, `
		INSERT INTO academic.class_meetings (id, section_id, weekday, starts_at, ends_at, room)
		OVERRIDING SYSTEM VALUE
		SELECT v.id, s.id, v.weekday, v.starts_at::time, v.ends_at::time, v.room
		FROM (VALUES (1000, 2, '07:30', '09:10', 'E101'), (1001, 6, '13:30', '16:30', 'H.201'))
			AS v (id, weekday, starts_at, ends_at, room)
		CROSS JOIN (SELECT min(id) AS id FROM academic.sections) AS s;
		INSERT INTO public.class_meetings (id, section_id, weekday, starts_at, ends_at, room)
		OVERRIDING SYSTEM VALUE SELECT 2000, min(id), 1, '07:30', '09:10', 'E101' FROM public.sections;
		INSERT INTO public.section_schedules (id, section_id, classroom_id, day_of_week, start_period, end_period)
		OVERRIDING SYSTEM VALUE
		SELECT 2000, (SELECT min(id) FROM public.sections), min(id), 2, 1, 2 FROM public.classrooms`); err != nil {
		t.Fatal(err)
	}
	var seeded int
	if err := pool.QueryRow(ctx, "SELECT count(*) - 1 FROM public.section_schedules").Scan(&seeded); err != nil || seeded == 0 {
		t.Fatalf("seeded schedules = %d, %v", seeded, err)
	}

	grades, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid split test database configuration")
	}
	grades.User = url.UserPassword("portal67_grades", testGradesPassword)
	if err := Migrate(ctx, dsn, "../../db", true, map[string]string{routing.Grades: grades.String()}); err != nil {
		t.Fatal(err)
	}

	var meetingTables int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM (VALUES (to_regclass('academic.class_meetings')), (to_regclass('registration.class_meetings'))) AS t (r)
		WHERE r IS NOT NULL`).Scan(&meetingTables); err != nil || meetingTables != 0 {
		t.Fatalf("class_meetings tables left = %d, %v", meetingTables, err)
	}
	var academicCount, registrationCount, stale int
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM academic.section_schedules),
			(SELECT count(*) FROM registration.section_schedules),
			(SELECT count(*) FROM academic.section_schedules WHERE id = 2000)`).Scan(&academicCount, &registrationCount, &stale); err != nil {
		t.Fatal(err)
	}
	if academicCount != seeded+2 || registrationCount != academicCount || stale != 0 {
		t.Fatalf("schedules: academic %d, registration %d, stale %d; want %d, %d, 0",
			academicCount, registrationCount, stale, seeded+2, seeded+2)
	}
	type converted struct {
		day, start, end int
		room, building  string
	}
	for id, want := range map[int64]converted{
		1000: {3, 1, 2, "E101", "E"},
		1001: {7, 6, 9, "H.201", "H"},
	} {
		var got converted
		if err := pool.QueryRow(ctx, `
			SELECT m.day_of_week, m.start_period, m.end_period, r.room_code, r.building
			FROM registration.section_schedules m JOIN registration.classrooms r ON r.id = m.classroom_id
			WHERE m.id = $1`, id).Scan(&got.day, &got.start, &got.end, &got.room, &got.building); err != nil {
			t.Fatalf("schedule %d: %v", id, err)
		}
		if got != want {
			t.Fatalf("schedule %d = %+v, want %+v", id, got, want)
		}
	}
	var e101 int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM academic.classrooms WHERE room_code = 'E101'").Scan(&e101); err != nil || e101 != 1 {
		t.Fatalf("E101 classrooms = %d, %v; want the seeded room reused", e101, err)
	}

	apply := func(event events.Event) {
		t.Helper()
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL ROLE portal67_registration"); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "SET LOCAL search_path TO registration"); err != nil {
				return err
			}
			return projections.For(routing.Registration)["academic"](ctx, tx, event)
		})
		if err != nil {
			t.Fatalf("registration projection of %s: %v", event.Type, err)
		}
	}
	// A new room and a session in it reach registration through events.
	var scheduleID int64
	if err := pool.QueryRow(ctx, `
		WITH room AS (
			INSERT INTO academic.classrooms (room_code, building, campus, room_capacity, room_type)
			VALUES ('B.11', 'B', 'CS2_LINH_TRUNG', 30, 'COMPUTER_LAB') RETURNING id
		)
		INSERT INTO academic.section_schedules (section_id, classroom_id, session_type, day_of_week, start_period, end_period)
		SELECT (SELECT min(id) FROM academic.sections), room.id, 'PRACTICE', 8, 11, 12 FROM room RETURNING id`).Scan(&scheduleID); err != nil {
		t.Fatal(err)
	}
	apply(loadEvent(t, ctx, pool, "academic", "academic.classroom.upserted"))
	apply(loadEvent(t, ctx, pool, "academic", "academic.schedule.upserted"))
	var campus string
	if err := pool.QueryRow(ctx, `
		SELECT r.campus FROM registration.section_schedules m JOIN registration.classrooms r ON r.id = m.classroom_id
		WHERE m.id = $1 AND m.session_type = 'PRACTICE' AND m.day_of_week = 8`, scheduleID).Scan(&campus); err != nil || campus != "CS2_LINH_TRUNG" {
		t.Fatalf("projected schedule campus = %q, %v", campus, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM academic.section_schedules WHERE id = $1", scheduleID); err != nil {
		t.Fatal(err)
	}
	apply(loadEvent(t, ctx, pool, "academic", "academic.schedule.deleted"))
	var left int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM registration.section_schedules WHERE id = $1", scheduleID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("deleted schedule still projected: %d, %v", left, err)
	}

	// Sections list their schedules in their events.
	if _, err := pool.Exec(ctx, "UPDATE academic.sections SET capacity = capacity + 1 WHERE id = (SELECT min(id) FROM academic.sections)"); err != nil {
		t.Fatal(err)
	}
	section := loadEvent(t, ctx, pool, "academic", "academic.section.upserted")
	var data struct {
		Schedules []struct {
			ID       int64  `json:"id"`
			RoomCode string `json:"room_code"`
		} `json:"schedules"`
	}
	if err := json.Unmarshal(section.Data, &data); err != nil || len(data.Schedules) == 0 || data.Schedules[0].RoomCode == "" {
		t.Fatalf("section event schedules = %+v, %v", data.Schedules, err)
	}

	// A snapshot publishes classrooms and schedules again.
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid split test database configuration")
	}
	config.ConnConfig.RuntimeParams["search_path"] = "academic"
	academicPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(academicPool.Close)
	count := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM academic.outbox
			WHERE type IN ('academic.classroom.upserted', 'academic.schedule.upserted')`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	published := count()
	if err := Republish(ctx, academicPool, routing.Academic); err != nil {
		t.Fatal(err)
	}
	var rooms int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM academic.classrooms").Scan(&rooms); err != nil {
		t.Fatal(err)
	}
	if got := count() - published; got != rooms+academicCount {
		t.Fatalf("Republish published %d classroom and schedule events, want %d", got, rooms+academicCount)
	}
}
