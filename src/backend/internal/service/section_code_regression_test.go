package service

import (
	"fmt"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

// Issue 35: section codes are unique within a course and term, not across courses.
func TestSectionCodeScopeAcrossCourses(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Academic)
	save := func(resource, payload string, want int) string {
		t.Helper()
		return call(6, "ACADEMIC_STAFF", "POST", "/api/academic/"+resource, payload, want)
	}
	course := func(code string) string {
		return pa5ID(t, save("courses", fmt.Sprintf(`{"code":"%s","name":"Section regression %s","credits":3,"kind":"course","department_id":"1","has_lab":false}`, code, code), 201))
	}
	a, b := course("QA3501"), course("QA3502")
	room := pa5ID(t, save("classrooms", `{"room_code":"QA35","building":"A","campus":"CS2_LINH_TRUNG","room_capacity":30,"room_type":"THEORY"}`, 201))
	section := func(cid string, start int) string {
		return fmt.Sprintf(`{"term_id":"1","course_id":"%s","section_code":"QA-35","capacity":25,"program_track":"STANDARD","cohort_year":2024,"schedules":[{"session_type":"THEORY","classroom_id":"%s","day_of_week":8,"start_period":%d,"end_period":%d}],"lecturers":[{"lecturer_id":"3","role":"PRIMARY"}]}`, cid, room, start, start+1)
	}
	sid := pa5ID(t, save("sections", section(a, 7), 201))
	save("sections", section(b, 9), 201)
	call(6, "ACADEMIC_STAFF", "PUT", "/api/academic/sections/"+sid, section(a, 11), 200)
	save("sections", section(a, 7), 409)
}
