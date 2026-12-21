package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

// Exercise the PA paths and the handoff paths against the same split gradebook,
// using only the grants available to the deployed service.
func TestGradeSheetHTTPAfterSplit(t *testing.T) {
	ctx, admin, dsn := serviceTestDB(t)
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("portal67_grades", testGradesPassword)
	pool, err := OpenDB(ctx, u.String(), routing.Grades)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := admin.Exec(ctx, "UPDATE grades.terms SET grading_closes_at = greatest(grading_closes_at, now() + interval '1 day')"); err != nil {
		t.Fatal(err)
	}
	var section, enrollment string
	var lecturer, reviewer, student int64
	err = admin.QueryRow(ctx, `
        SELECT s.public_id::text, e.public_id::text, s.lecturer_id,e.student_id,
            (SELECT min(id) FROM grades.users WHERE role = 'ACADEMIC_STAFF')
        FROM grades.sections s JOIN grades.enrollments e ON e.section_id = s.id
        WHERE e.status='enrolled' AND
            (SELECT count(*) FROM grades.enrollments WHERE section_id = s.id) = 1
            AND NOT EXISTS (SELECT 1 FROM grades.grades WHERE enrollment_id = e.id)
        ORDER BY s.id LIMIT 1`).Scan(&section, &enrollment, &lecturer, &student, &reviewer)
	if err != nil {
		t.Fatal(err)
	}
	sign, verify := authntest.Keys(t)
	h := app.NewDomainHandler(routing.Grades, pool, verify, nil)
	teacher := authntest.Bearer(t, sign, lecturer, "LECTURER")
	staff := authntest.Bearer(t, sign, reviewer, "ACADEMIC_STAFF")
	path := "/api/grades/sections/" + section
	call := func(token, method, route, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, route, strings.NewReader(body))
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, route, w.Code, w.Body.String(), want)
		}
		return w.Body.String()
	}
	call(staff, http.MethodPut, path+"/rubric", `{"version":0,"components":[{"name":"Exam","weight_basis_points":10000}]}`, 200)
	scores := func(value string) string {
		return fmt.Sprintf(`{"version":1,"scores":[{"component":"Exam","enrollment_id":%q,"score":%s}]}`, enrollment, value)
	}
	for _, raw := range []string{"null", "8.25", "8.20000001"} {
		var invalid struct {
			Code string `json:"code"`
		}
		body := call(teacher, http.MethodPut, path, scores(raw), 400)
		if err := json.Unmarshal([]byte(body), &invalid); err != nil || invalid.Code == "" || (raw != "null" && invalid.Code != "INVALID_SCORE_PRECISION") {
			t.Fatalf("invalid score %s: %s", raw, body)
		}
	}
	call(teacher, http.MethodPut, path, scores("8.2"), 200)
	call(teacher, http.MethodPost, path+"/submit", `{"version":2}`, 200)
	review := call(staff, "GET", path+"/sheet", "", 200)
	if !strings.Contains(review, `"students":[`) || !strings.Contains(review, `"bands":[`) || !strings.Contains(review, `"institutional_id"`) {
		t.Fatal("missing review roster or grading scale")
	}
	if strings.Contains(call(teacher, "GET", path+"/sheet", "", 200), `"students"`) {
		t.Fatal("review roster in lecturer response")
	}
	const queue = "/api/grades/sheets/submitted"
	call(teacher, "GET", queue, "", 403)
	if !strings.Contains(call(staff, "GET", queue, "", 200), `"student_count":1`) {
		t.Fatal("missing submission")
	}
	call(teacher, http.MethodPost, path+"/finalize", `{"version":3}`, 403)
	call(staff, http.MethodPost, path+"/return", `{"version":3,"status":"FINALIZED","reason":"Check"}`, 400)
	call(staff, http.MethodPost, path+"/return", `{"version":3,"reason":"Check"}`, 200)
	if strings.TrimSpace(call(staff, "GET", queue, "", 200)) != "[]" || !strings.Contains(call(teacher, "GET", path+"/sheet", "", 200), `"return_reason":"Check"`) {
		t.Fatal("returned sheet or reason missing")
	}
	call(teacher, http.MethodPost, path+"/submit", `{"version":4}`, 200)
	// A failed publication event must roll back both official grades and sheet state.
	if _, err := admin.Exec(ctx, "ALTER TABLE grades.outbox ADD CONSTRAINT fail_publish CHECK (type <> 'grades.grade_sheet.finalized') NOT VALID"); err != nil {
		t.Fatal(err)
	}
	call(staff, http.MethodPost, path+"/finalize", `{"version":5}`, 500)
	var unchanged bool
	if err := admin.QueryRow(ctx, `SELECT sh.status='SUBMITTED' AND sh.version=5 AND
		NOT EXISTS (SELECT FROM grades.grades g JOIN grades.enrollments e ON e.id=g.enrollment_id WHERE e.section_id=s.id)
		FROM grades.grade_sheets sh JOIN grades.sections s ON sh.section_id=s.id WHERE s.public_id=$1`, section).Scan(&unchanged); err != nil || !unchanged {
		t.Fatalf("partial grade publication: %v", err)
	}
	if _, err := admin.Exec(ctx, "ALTER TABLE grades.outbox DROP CONSTRAINT fail_publish"); err != nil {
		t.Fatal(err)
	}
	call(staff, http.MethodPost, path+"/finalize", `{"version":5}`, 200)
	call(teacher, http.MethodPut, path+"/components", scores("9.0"), 403)
	assertRecipients(t, ctx, admin, dsn, "grades.grade_sheet.submitted", reviewer)
	assertRecipients(t, ctx, admin, dsn, "grades.grade_sheet.returned", lecturer)
	assertRecipients(t, ctx, admin, dsn, "grades.grade_sheet.finalized", student)
	assertRecipients(t, ctx, admin, dsn, "grades.grade.recorded")
	correction := fmt.Sprintf(`{"section_id":%q,"version":6,"enrollment_id":%q,"component":"Exam","score":9.5,"reason":"Verified correction"}`, section, enrollment)
	call(staff, http.MethodPost, "/api/grades/corrections", correction, 200)
	call(staff, http.MethodPost, "/api/grades/corrections", correction, 409)
	var score float64
	if err := pool.QueryRow(ctx, `SELECT g.score::float8 FROM grades g JOIN enrollments e ON e.id=g.enrollment_id WHERE e.public_id=$1::text::uuid`, enrollment).Scan(&score); err != nil || score != 9.5 {
		t.Fatalf("published score: %v, %v", score, err)
	}
	assertRecipients(t, ctx, admin, dsn, "grades.grade.recorded", student)
	checkEventContracts(t, ctx, admin, "grades")
}
