package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/notification"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func domainPool(t *testing.T, ctx context.Context, dsn, owner string) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["role"] = "portal67_" + owner
	cfg.ConnConfig.RuntimeParams["search_path"] = owner
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func domainRequest(t *testing.T, ctx context.Context, dsn, owner string) func(int64, string, string, string, string, int) string {
	t.Helper()
	sign, verify := authntest.Keys(t)
	h := app.NewDomainHandler(owner, domainPool(t, ctx, dsn, owner), verify, nil)
	return func(id int64, role, method, path, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == http.MethodDelete {
			r.Header.Set("Idempotency-Key", "test-drop")
		}
		r.Header.Set("Authorization", authntest.Bearer(t, sign, id, role))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d %s want %d", method, path, w.Code, w.Body.String(), want)
		}
		return strings.TrimSpace(w.Body.String())
	}
}

func TestWindowLifecycle(t *testing.T) {
	ctx, admin, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Registration)
	const path = "/api/registration/windows"
	if _, err := admin.Exec(ctx, "DELETE FROM registration.registration_windows"); err != nil {
		t.Fatal(err)
	}
	put := func(version int, status string, want int) string {
		body := fmt.Sprintf(`{"version":%d,"term_id":"1","program_track":"STANDARD","cohort_year":2024,"opens_at":"2026-01-01T00:00:00Z","closes_at":"2027-01-01T00:00:00Z","drop_deadline":"2026-06-01T00:00:00Z","status":"%s"}`, version, status)
		return call(6, "ACADEMIC_STAFF", http.MethodPut, path, body, want)
	}
	put(0, "SUSPENDED", 409)
	put(0, "SCHEDULED", 200)
	put(0, "OPEN", 409)
	put(1, "OPEN", 200)
	put(2, "SCHEDULED", 409)
	put(2, "OPEN", 200)
	put(3, "SUSPENDED", 200)
	put(4, "OPEN", 200)
	var count int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM registration.outbox WHERE type='registration.window.opened'").Scan(&count); err != nil || count != 2 {
		t.Fatalf("opened: %d %v", count, err)
	}
	var windows []struct{ Version int64 }
	data := call(1, "STUDENT", "GET", path+"?term_id=1", "", 200)
	if err := json.Unmarshal([]byte(data), &windows); err != nil || len(windows) != 1 || windows[0].Version != 5 {
		t.Fatal(data, err)
	}
	if _, err := admin.Exec(ctx, "UPDATE registration.users SET cohort_year=2025 WHERE id=2"); err != nil {
		t.Fatal(err)
	}
	if rows := call(2, "STUDENT", "GET", path, "", 200); rows != "[]" {
		t.Fatal(rows)
	}
	call(1, "STUDENT", "PUT", path, "{}", 403)
	call(3, "LECTURER", "GET", path, "", 403)
	if _, err := admin.Exec(ctx, "UPDATE notification.users SET cohort_year=2025 WHERE id=2"); err != nil {
		t.Fatal(err)
	}
	assertRecipients(t, ctx, admin, dsn, "registration.window.opened", 1)
	checkEventContracts(t, ctx, admin, "registration")
}

func assertRecipients(t *testing.T, ctx context.Context, admin *pgxpool.Pool, dsn, kind string, want ...int64) {
	t.Helper()
	event := loadEvent(t, ctx, admin, strings.Split(kind, ".")[0], kind)
	pool := domainPool(t, ctx, dsn, routing.Notification)
	for range 2 {
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return notification.Project(ctx, tx, event) }); err != nil {
			t.Fatal(err)
		}
	}
	var got []int64
	if err := pool.QueryRow(ctx, "SELECT array_agg(recipient_id ORDER BY recipient_id) FROM notifications WHERE event_id=$1", event.ID.String()).Scan(&got); err != nil || !slices.Equal(got, want) {
		t.Fatalf("%s: recipients %v, want %v: %v", kind, got, want, err)
	}
}

func TestAnnouncementAudience(t *testing.T) {
	ctx, admin, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Affairs)
	const path = "/api/affairs/announcements"
	call(1, "STUDENT", "GET", path+"/audiences", "", 403)
	if targets := call(5, "AFFAIRS_STAFF", "GET", path+"/audiences", "", 200); !strings.Contains(targets, `"code":"IT"`) || !strings.Contains(targets, `"code":"FIT"`) {
		t.Fatal(targets)
	}
	if _, err := admin.Exec(ctx, `UPDATE academic.students SET program_id=2 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	call(1, "STUDENT", "POST", path, "{}", 403)
	call(6, "ACADEMIC_STAFF", "POST", path, "{}", 403)
	for _, target := range []string{`"GLOBAL","faculty_id":"1"`, `"FACULTY"`, `"PROGRAM","program_id":"9999"`, `"PROGRAM","program_id":"1","faculty_id":"1"`} {
		call(5, "AFFAIRS_STAFF", "POST", path, `{"title":"Invalid","body_markdown":"x","audience_type":`+target+"}", 400)
	}
	call(5, "AFFAIRS_STAFF", "POST", path, `{"title":"Empty","body_markdown":"  ","audience_type":"GLOBAL"}`, 400)
	for _, target := range []string{`"GLOBAL"`, `"FACULTY","faculty_id":"1"`, `"PROGRAM","program_id":"1"`} {
		call(5, "AFFAIRS_STAFF", "POST", path, `{"title":"News","body_markdown":"**hello**","audience_type":`+target+"}", 201)
	}
	for _, tc := range []struct {
		id   int64
		role string
		n    int
	}{{1, "STUDENT", 3}, {2, "STUDENT", 2}, {3, "LECTURER", 2}, {5, "AFFAIRS_STAFF", 3}, {6, "ACADEMIC_STAFF", 1}} {
		got := call(tc.id, tc.role, "GET", path+"?program_id=1", "", 200)
		if strings.Count(got, "**hello**") != tc.n || strings.Contains(got, "Invalid") || tc.n < 3 && strings.Contains(got, "PROGRAM") {
			t.Fatal(tc, got)
		}
	}
}

func TestSectionScopeAfterSplit(t *testing.T) {
	ctx, admin, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Registration)
	pool := domainPool(t, ctx, dsn, routing.Registration)
	const path = "/api/registration/sections"
	if _, err := admin.Exec(ctx, `
		UPDATE registration.registration_windows SET opens_at=now()-interval '1 day',closes_at=now()+interval '1 day',drop_deadline=now()+interval '1 day',status='OPEN';
		UPDATE academic.courses SET department_id=1 WHERE id=(SELECT course_id FROM academic.sections WHERE id=9);
		UPDATE academic.sections SET cohort_year=2025 WHERE id=9`); err != nil {
		t.Fatal(err)
	}
	project := func(kind string) {
		e := loadEvent(t, ctx, admin, "academic", "academic."+kind+".upserted")
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return projections.For("registration")["academic"](ctx, tx, e) }); err != nil {
			t.Fatal(err)
		}
	}
	project("course")
	project("section")
	var term int
	var campus string
	if err := admin.QueryRow(ctx, `SELECT s.term_id,r.campus FROM registration.sections s JOIN registration.section_schedules m ON m.section_id=s.id JOIN registration.classrooms r ON r.id=m.classroom_id WHERE s.id=9 LIMIT 1`).Scan(&term, &campus); err != nil {
		t.Fatal(err)
	}
	list := func(id int64, role, query string, want bool) {
		t.Helper()
		var rows []struct{ ID string }
		data := call(id, role, "GET", path+query, "", 200)
		if err := json.Unmarshal([]byte(data), &rows); err != nil {
			t.Fatal(err)
		}
		seen := false
		for _, row := range rows {
			if row.ID == "9" {
				seen = true
			}
		}
		if seen != want {
			t.Fatalf("%s %s: section 9 visible=%v", role, query, seen)
		}
	}
	list(6, "ACADEMIC_STAFF", "?department_id=1&cohort_year=2025&campus="+campus, true)
	list(6, "ACADEMIC_STAFF", "?department_id=999", false)
	list(6, "ACADEMIC_STAFF", "?cohort_year=2024", false)
	list(1, "STUDENT", "?cohort_year=2025", false)
	call(1, "STUDENT", "GET", path+"?campus=invalid", "", 400)
	call(1, "STUDENT", "GET", path+"?cohort_year=1", "", 400)
	if got := call(1, "STUDENT", "GET", path+"/9/eligibility", "", 403); !strings.Contains(got, "COHORT_RESTRICTED") {
		t.Fatal(got)
	}
	call(1, "STUDENT", "POST", "/api/registration/planner/save", fmt.Sprintf(`{"term_id":"%d","name":"Plan","section_ids":["9"]}`, term), 400)
	if _, err := admin.Exec(ctx, "UPDATE academic.sections SET cohort_year=NULL WHERE id=9"); err != nil {
		t.Fatal(err)
	}
	project("section")
	list(1, "STUDENT", "?department_id=1&cohort_year=2024", true)

	// An explicit empty array clears the draft without deleting its name or changing enrollment.
	const save = "/api/registration/planner/save"
	body := fmt.Sprintf(`{"term_id":"%d","name":"Plan","section_ids":["9"]}`, term)
	call(1, "STUDENT", "POST", save, body, 200)
	call(1, "STUDENT", "POST", save, strings.Replace(body, `["9"]`, `[]`, 1), 200)
	got := call(1, "STUDENT", "GET", fmt.Sprintf("/api/registration/planner/mine?term_id=%d", term), "", 200)
	var plans []struct {
		Name     string
		Sections []string `json:"section_ids"`
	}
	if err := json.Unmarshal([]byte(got), &plans); err != nil {
		t.Fatal(err)
	}
	for _, plan := range plans {
		if plan.Name == "Plan" && plan.Sections != nil && len(plan.Sections) == 0 {
			return
		}
	}
	t.Fatalf("cleared plan missing from %s", got)
}

func TestTuitionTextLimitsAfterSplit(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Affairs)
	for _, tc := range []struct {
		path, field    string
		length, status int
	}{
		{"charges", "description", 0, 400},
		{"charges", "description", 1, 201},
		{"charges", "description", 200, 201},
		{"charges", "description", 201, 400},
		{"payments", "note", 500, 201},
		{"payments", "note", 501, 400},
	} {
		body := fmt.Sprintf(`{"student_id":"1","term_id":"1","amount_vnd":1000,"%s":"%s"}`, tc.field, strings.Repeat("ế", tc.length))
		call(5, "AFFAIRS_STAFF", "POST", "/api/affairs/staff/"+tc.path, body, tc.status)
	}
}

func TestAcademicSetupAfterSplit(t *testing.T) {
	ctx, admin, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Academic)
	registration := domainRequest(t, ctx, dsn, routing.Registration)
	const root = "/api/academic/"
	var start int64
	if err := admin.QueryRow(ctx, "SELECT coalesce(max(seq),0) FROM academic.outbox").Scan(&start); err != nil {
		t.Fatal(err)
	}
	save := func(path, body string, want int) string {
		t.Helper()
		method := "POST"
		if strings.Contains(path, "/") {
			method = "PUT"
		}
		result := call(6, "ACADEMIC_STAFF", method, root+path, body, want)
		if want >= 400 {
			return ""
		}
		var record struct{ ID string }
		if err := json.Unmarshal([]byte(result), &record); err != nil || record.ID == "" {
			t.Fatal(result)
		}
		return record.ID
	}
	call(3, "LECTURER", "POST", root+"sections", "{}", 403)
	call(5, "AFFAIRS_STAFF", "POST", root+"courses", "{}", 403)
	call(1, "STUDENT", "PUT", root+"classrooms/1", "{}", 403)
	if got := call(6, "ACADEMIC_STAFF", "GET", root+"departments", "", 200); !strings.Contains(got, `"department_code":"SE"`) {
		t.Fatal(got)
	}
	const course = `{"code":"LAB900","name":"Labs","credits":3,"kind":"course","department_id":"1","has_lab":true}`
	const room = `{"room_code":"NewRoom","building":"A","campus":"CS2_LINH_TRUNG","room_capacity":30,"room_type":"THEORY"}`
	save("courses", "{}", 400)
	save("classrooms", "{}", 400)
	save("sections", "{}", 400)
	save("courses", strings.Replace(course, `"1"`, `"99999"`, 1), 400)
	cid := save("courses", course, 201)
	save("courses", course, 409)
	save("courses/"+cid, strings.Replace(course, "Labs", "New labs", 1), 200)
	save("courses/99999", course, 404)
	rid := save("classrooms", room, 201)
	lab := save("classrooms", strings.NewReplacer("NewRoom", "LabRoom", "THEORY", "COMPUTER_LAB").Replace(room), 201)
	save("classrooms/"+rid, strings.Replace(room, "NewRoom", "NewHall", 1), 200)
	theory := fmt.Sprintf(`{"session_type":"THEORY","classroom_id":"%s","day_of_week":8,"start_period":9,"end_period":10}`, rid)
	practice := fmt.Sprintf(`{"session_type":"PRACTICE","classroom_id":"%s","day_of_week":8,"start_period":11,"end_period":12}`, lab)
	section := fmt.Sprintf(`{"term_id":"1","course_id":"%s","section_code":"LAB-900","capacity":25,"program_track":"STANDARD","cohort_year":2024,"schedules":[%s,%s],"lecturers":[{"lecturer_id":"3","role":"PRIMARY"},{"lecturer_id":"4","role":"TA"}]}`, cid, theory, practice)
	for _, change := range [][2]string{{"25", "40"}, {"," + practice, ""}, {theory + ",", ""}, {`"day_of_week":8`, `"day_of_week":1`}, {"PRIMARY", "TA"}, {"STANDARD", "INVALID"}, {"2024", "1990"}, {practice, strings.Replace(practice, `"`+lab+`"`, `"`+rid+`"`, 1)}, {practice, strings.Replace(practice, ":11", ":10", 1)}, {`"lecturer_id":"4"`, `"lecturer_id":"1"`}} {
		save("sections", strings.Replace(section, change[0], change[1], 1), 400)
	}
	sid := save("sections", section, 201)
	save("sections", strings.Replace(section, "LAB-900", "LAB-901", 1), 409)
	save("courses/"+cid, strings.Replace(course, "true", "false", 1), 409)
	save("classrooms/"+rid, strings.Replace(room, "30", "5", 1), 409)
	save("sections/"+sid, strings.Replace(section, `"lecturer_id":"4"`, `"lecturer_id":"1"`, 1), 400)
	var count int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM academic.section_schedules WHERE section_id=$1", sid).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
	save("sections/"+sid, strings.Replace(section, "25", "24", 1), 200)
	if got := call(6, "ACADEMIC_STAFF", "GET", root+"sections/"+sid+"/lecturers", "", 200); !strings.Contains(got, "TA") {
		t.Fatal(got)
	}
	rows, err := admin.Query(ctx, "SELECT payload FROM academic.outbox WHERE seq>$1 ORDER BY seq", start)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		t.Fatal(err)
	}
	pool := domainPool(t, ctx, dsn, routing.Registration)
	seenDraft := false
	for _, raw := range stream {
		var e events.Event
		if err := json.Unmarshal(raw, &e); err != nil {
			t.Fatal(err)
		}
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return projections.For("registration")["academic"](ctx, tx, e) }); err != nil {
			t.Fatal(e.Type, err)
		}
		if e.Type == "academic.section.upserted" {
			got := registration(1, "STUDENT", "GET", root+"sections?q=LAB900", "", 200)
			if strings.Contains(string(e.Data), "DRAFT") {
				seenDraft = true
				if got != "[]" {
					t.Fatalf("draft leaked %s", got)
				}
			} else if !strings.Contains(got, "PRACTICE") || !strings.Contains(got, "THEORY") {
				t.Fatalf("incomplete published section %s", got)
			}
		}
	}
	if !seenDraft {
		t.Fatal("missing draft projection")
	}
	got := registration(1, "STUDENT", "GET", root+"sections?q=LAB900&department_id=1&campus=CS2_LINH_TRUNG", "", 200)
	if !strings.Contains(got, `"capacity":24`) || strings.Count(got, "session_type") != 2 {
		t.Fatal(got)
	}
	checkEventContracts(t, ctx, admin, "academic")
}
