package service

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/notification"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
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
}
