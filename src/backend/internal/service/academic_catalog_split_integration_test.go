package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/academics"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestAcademicCatalogSplit(t *testing.T) {
	ctx, pool, dsn := serviceTestDB(t)
	// These fixtures exist only in the Academic schema.
	if _, err := pool.Exec(ctx, `
		INSERT INTO academic.programs (program_code, program_name, program_type, faculty_id)
		SELECT 'SPLIT-PROJECT', 'Split project program', 'PROJECT_BASED', id
		FROM academic.faculties WHERE faculty_code = 'FIT';
		INSERT INTO academic.classrooms (room_code, building, campus, room_capacity, room_type)
		VALUES ('SPLIT-ROOM', 'SPLIT', 'CS2_LINH_TRUNG', 24, 'COMPUTER_LAB'),
			('SPLIT-ROOM', 'SPLIT', 'CS1_NV_CU', 48, 'THEORY');
		INSERT INTO academic.courses (code, name, credits, kind, has_lab)
		VALUES ('SPLIT-Z', 'Split catalog 100% Lab', 3, 'specialized_topic', true),
			('SPLIT-A', 'Split catalog 1000 Theory', 2, 'course', false)`); err != nil {
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["role"] = "portal67_academic"
	config.ConnConfig.RuntimeParams["search_path"] = routing.Academic
	academicPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(academicPool.Close)
	signer, verifier := authntest.Keys(t)
	backend := app.NewDomainHandler(routing.Academic, academicPool, verifier, nil)
	get := func(t *testing.T, path string, role auth.Role, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/academic/"+path, nil)
		if role != "" {
			req.Header.Set("Authorization", authntest.Bearer(t, signer, 1, string(role)))
		}
		w := httptest.NewRecorder()
		backend.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s as %q = %d (%s), want %d", path, role, w.Code, w.Body.String(), status)
		}
		return w.Body.Bytes()
	}

	for _, endpoint := range []string{"programs", "classrooms", "courses"} {
		t.Run(endpoint+"/permissions", func(t *testing.T) {
			get(t, endpoint, "", http.StatusUnauthorized)
			get(t, endpoint, auth.RoleAffairsStaff, http.StatusForbidden)
			get(t, endpoint, auth.RoleSystemAdmin, http.StatusForbidden)
			for _, role := range []auth.Role{
				auth.RoleStudent, auth.RoleLecturer, auth.RoleAcademicStaff,
			} {
				get(t, endpoint, role, http.StatusOK)
			}
		})
	}

	t.Run("program fields", func(t *testing.T) {
		var programs []academics.Program
		if err := json.Unmarshal(get(t, "programs", auth.RoleStudent, http.StatusOK), &programs); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(programs, func(p academics.Program) bool { return p.ProgramCode == "SPLIT-PROJECT" })
		if i < 0 {
			t.Fatal("Academic-only program is missing")
		}
		p := programs[i]
		if p.ID <= 0 || p.FacultyID <= 0 || p.ProgramType != "PROJECT_BASED" || p.ProgramName != "Split project program" {
			t.Errorf("program = %+v", p)
		}
	})

	t.Run("classrooms across campuses", func(t *testing.T) {
		var rooms []academics.CatalogClassroom
		if err := json.Unmarshal(get(t, "classrooms", auth.RoleLecturer, http.StatusOK), &rooms); err != nil {
			t.Fatal(err)
		}
		rooms = slices.DeleteFunc(rooms, func(r academics.CatalogClassroom) bool { return r.RoomCode != "SPLIT-ROOM" })
		if len(rooms) != 2 {
			t.Fatalf("Academic-only rooms = %+v", rooms)
		}
		first, second := rooms[0], rooms[1]
		if first.ID <= 0 || second.ID <= 0 || first.ID == second.ID ||
			first.Campus != "CS1_NV_CU" || first.Building != "SPLIT" || first.RoomCapacity != 48 || first.RoomType != "THEORY" ||
			second.Campus != "CS2_LINH_TRUNG" || second.Building != "SPLIT" || second.RoomCapacity != 24 || second.RoomType != "COMPUTER_LAB" {
			t.Errorf("rooms = %+v", rooms)
		}
	})

	t.Run("course search", func(t *testing.T) {
		tests := []struct {
			query string
			codes []string
		}{
			{query: "  sPlIt CaTaLoG ", codes: []string{"SPLIT-A", "SPLIT-Z"}},
			{query: "split-a", codes: []string{"SPLIT-A"}},
			{query: "split catalog 100%", codes: []string{"SPLIT-Z"}},
			{query: "split catalog 100_", codes: []string{}},
		}
		for _, test := range tests {
			body := get(t, "courses?q="+url.QueryEscape(test.query), auth.RoleAcademicStaff, http.StatusOK)
			var courses []academics.CatalogCourse
			if err := json.Unmarshal(body, &courses); err != nil {
				t.Fatal(err)
			}
			var codes []string
			for _, course := range courses {
				codes = append(codes, course.Code)
				if course.ID <= 0 || course.HasLab != (course.Code == "SPLIT-Z") {
					t.Errorf("q=%q: course = %+v", test.query, course)
				}
			}
			if !slices.Equal(codes, test.codes) || courses == nil {
				t.Errorf("q=%q: response = %s, want array with course codes %v", test.query, body, test.codes)
			}
		}
	})
}
