package academics

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/dbx"
)

// Program is a degree program and its academic track.
type Program struct {
	ID          int64  `json:"id,string"`
	ProgramCode string `json:"program_code"`
	ProgramName string `json:"program_name"`
	ProgramType string `json:"program_type"`
	FacultyID   int64  `json:"faculty_id,string"`
}

// CatalogClassroom includes the capacity and type of a room in the inventory.
type CatalogClassroom struct {
	Classroom
	RoomCapacity int32  `json:"room_capacity"`
	RoomType     string `json:"room_type"`
}

// CatalogCourse includes the course's lab requirement.
type CatalogCourse struct {
	Course
	DepartmentID *int64 `json:"department_id,string,omitempty"`
	HasLab       bool   `json:"has_lab"`
}

func (s *Service) Programs(ctx context.Context) ([]Program, error) {
	return s.store.listPrograms(ctx)
}

func (s *Service) Classrooms(ctx context.Context) ([]CatalogClassroom, error) {
	return s.store.listClassrooms(ctx)
}

func (s *Service) Courses(ctx context.Context, query string) ([]CatalogCourse, error) {
	return s.store.listCourses(ctx, query)
}

func (s *Store) listPrograms(ctx context.Context) ([]Program, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, program_code, program_name, program_type, faculty_id
		FROM programs
		ORDER BY program_code`)
	if err != nil {
		return nil, fmt.Errorf("query programs: %w", err)
	}
	return pgx.AppendRows([]Program{}, rows, pgx.RowToStructByPos[Program])
}

func (s *Store) listClassrooms(ctx context.Context) ([]CatalogClassroom, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, room_code, building, campus, room_capacity, room_type
		FROM classrooms
		ORDER BY campus, building, room_code`)
	if err != nil {
		return nil, fmt.Errorf("query classrooms: %w", err)
	}
	return pgx.AppendRows([]CatalogClassroom{}, rows, pgx.RowToStructByPos[CatalogClassroom])
}

func (s *Store) listCourses(ctx context.Context, query string) ([]CatalogCourse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, code, name, credits, kind, department_id, has_lab
		FROM courses
		WHERE code ILIKE $1 OR name ILIKE $1
		ORDER BY code`, dbx.ContainsPattern(query))
	if err != nil {
		return nil, fmt.Errorf("query courses: %w", err)
	}
	return pgx.AppendRows([]CatalogCourse{}, rows, pgx.RowToStructByPos[CatalogCourse])
}

func validCampus(campus string) bool { return campus == "CS1_NV_CU" || campus == "CS2_LINH_TRUNG" }

// CatalogLecturer is an active lecturer eligible for a section assignment.
type CatalogLecturer struct {
	ID              int64  `json:"id,string"`
	InstitutionalID string `json:"institutional_id"`
	FullName        string `json:"full_name"`
}

func (s *Service) Lecturers(ctx context.Context) ([]CatalogLecturer, error) {
	return s.store.listLecturers(ctx)
}

func (s *Store) listLecturers(ctx context.Context) ([]CatalogLecturer, error) {
	// Match replaceLecturers, including newly provisioned users without a section or department.
	rows, err := s.db.Query(ctx, `
  SELECT id, institutional_id, full_name
  FROM users WHERE role = 'LECTURER' AND is_active
  ORDER BY full_name, institutional_id, id`)
	if err != nil {
		return nil, fmt.Errorf("query lecturers: %w", err)
	}
	return pgx.AppendRows([]CatalogLecturer{}, rows, pgx.RowToStructByPos[CatalogLecturer])
}
