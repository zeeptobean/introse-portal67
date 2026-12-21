package academics

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type CourseSetup struct {
	Code       string     `json:"code"`
	Name       string     `json:"name"`
	Credits    int16      `json:"credits"`
	Kind       CourseKind `json:"kind"`
	Department int64      `json:"department_id,string"`
	HasLab     bool       `json:"has_lab"`
}

type ClassroomSetup struct {
	RoomCode string `json:"room_code"`
	Building string `json:"building"`
	Campus   string `json:"campus"`
	Capacity int32  `json:"room_capacity"`
	RoomType string `json:"room_type"`
}

type SessionSetup struct {
	Classroom int64       `json:"classroom_id,string"`
	Type      SessionType `json:"session_type"`
	Day       int16       `json:"day_of_week"`
	Start     int16       `json:"start_period"`
	End       int16       `json:"end_period"`
}

type SectionSetup struct {
	Course    int64                `json:"course_id,string"`
	Term      int64                `json:"term_id,string"`
	Code      string               `json:"section_code"`
	Capacity  int32                `json:"capacity"`
	Track     string               `json:"program_track"`
	Cohort    *int16               `json:"cohort_year"`
	Cross     bool                 `json:"is_cross_enrollment_allowed"`
	Status    string               `json:"publication_status"`
	Lecturers []LecturerAssignment `json:"lecturers"`
	Sessions  []SessionSetup       `json:"schedules"`
}

type setupError string

func (e setupError) Error() string { return string(e) }

var errSetupConflict = errors.New("change conflicts with an existing section or room booking")

func validText(value string, limit int) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}

func (s *Store) saveCourse(ctx context.Context, id int64, c CourseSetup) (int64, error) {
	c.Code, c.Name = strings.TrimSpace(c.Code), strings.TrimSpace(c.Name)
	if !validText(c.Code, 20) || !validText(c.Name, 200) || c.Credits <= 0 || c.Department <= 0 || (c.Kind != KindCourse && c.Kind != KindSpecializedTopic) {
		return 0, setupError("provide a course code, name, positive credits, department and valid kind")
	}
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if id == 0 {
			return tx.QueryRow(ctx, `INSERT INTO courses(code,name,credits,kind,department_id,has_lab) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, c.Code, c.Name, c.Credits, c.Kind, c.Department, c.HasLab).Scan(&id)
		}
		var oldLab bool
		if err := tx.QueryRow(ctx, "SELECT has_lab FROM courses WHERE id=$1 FOR UPDATE", id).Scan(&oldLab); err != nil {
			return err
		}
		if oldLab != c.HasLab {
			var used bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM sections WHERE course_id=$1)", id).Scan(&used); err != nil {
				return err
			}
			if used {
				return errSetupConflict
			}
		}
		_, err := tx.Exec(ctx, `UPDATE courses SET code=$2,name=$3,credits=$4,kind=$5,department_id=$6,has_lab=$7 WHERE id=$1`, id, c.Code, c.Name, c.Credits, c.Kind, c.Department, c.HasLab)
		return err
	})
	return id, err
}

func (s *Store) saveRoom(ctx context.Context, id int64, r ClassroomSetup) (int64, error) {
	r.RoomCode, r.Building = strings.TrimSpace(r.RoomCode), strings.TrimSpace(r.Building)
	if !validText(r.RoomCode, 20) || !validText(r.Building, 30) || !validCampus(r.Campus) || r.Capacity <= 0 ||
		(r.RoomType != "HALL" && r.RoomType != "THEORY" && r.RoomType != "COMPUTER_LAB") {
		return 0, setupError("invalid room code, building, campus, capacity or room type")
	}
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if id == 0 {
			return tx.QueryRow(ctx, `INSERT INTO classrooms(room_code,building,campus,room_capacity,room_type) VALUES($1,$2,$3,$4,$5) RETURNING id`, r.RoomCode, r.Building, r.Campus, r.Capacity, r.RoomType).Scan(&id)
		}
		if err := tx.QueryRow(ctx, "SELECT id FROM classrooms WHERE id=$1 FOR UPDATE", id).Scan(&id); err != nil {
			return err
		}
		var invalid bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM section_schedules m JOIN sections s ON s.id=m.section_id
   WHERE m.classroom_id=$1 AND (s.capacity>$2 OR (m.session_type='PRACTICE' AND $3::text<>'COMPUTER_LAB')))`, id, r.Capacity, r.RoomType).Scan(&invalid); err != nil {
			return err
		}
		if invalid {
			return errSetupConflict
		}
		_, err := tx.Exec(ctx, `UPDATE classrooms SET room_code=$2,building=$3,campus=$4,room_capacity=$5,room_type=$6 WHERE id=$1`, id, r.RoomCode, r.Building, r.Campus, r.Capacity, r.RoomType)
		return err
	})
	return id, err
}

func (c SectionSetup) validate() error {
	if c.Term <= 0 || c.Course <= 0 || !validText(c.Code, 30) || c.Capacity <= 0 {
		return setupError("term, course, section code and positive capacity are required")
	}
	if (c.Track != "STANDARD" && c.Track != "PROJECT_BASED") || (c.Cross && c.Track != "STANDARD") || c.Cohort != nil && (*c.Cohort < 2000 || *c.Cohort > 2100) {
		return setupError("invalid section track, cohort or cross-registration setting")
	}
	if c.Status != "DRAFT" && c.Status != "PUBLISHED" && c.Status != "CLOSED" {
		return setupError("invalid publication_status")
	}
	if err := validateLecturers(c.Lecturers); err != nil {
		return err
	}
	var occupied [9][13]bool
	theory := false
	for _, m := range c.Sessions {
		if m.Classroom <= 0 || m.Day < 2 || m.Day > 8 || m.Start < 1 || m.End < m.Start || m.End > 12 || (m.Type != SessionPractice && m.Type != SessionTheory) {
			return setupError("invalid classroom, session type, day or periods")
		}
		for i := m.Start; i <= m.End; i++ {
			if occupied[m.Day][i] {
				return setupError("section sessions overlap")
			}
			occupied[m.Day][i] = true
		}
		theory = theory || m.Type == SessionTheory
	}
	if !theory {
		return setupError("a theory session is required")
	}
	return nil
}

func (c SectionSetup) checkReferences(ctx context.Context, tx pgx.Tx, id int64) error {
	// Serialize same-term setup before checking bookings, including empty rooms.
	var lab bool
	err := tx.QueryRow(ctx, `SELECT c.has_lab FROM courses c CROSS JOIN terms t WHERE c.id=$1 AND t.id=$2 FOR SHARE OF c FOR UPDATE OF t`, c.Course, c.Term).Scan(&lab)
	if errors.Is(err, pgx.ErrNoRows) {
		return setupError("unknown course or term")
	}
	if err != nil {
		return err
	}
	var duplicate bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM sections WHERE term_id=$1 AND course_id=$2 AND section_code=$3 AND id<>$4)", c.Term, c.Course, c.Code, id).Scan(&duplicate); err != nil {
		return err
	}
	if duplicate {
		return errSetupConflict
	}
	teachers := make([]int64, len(c.Lecturers))
	for i, a := range c.Lecturers {
		teachers[i] = a.LecturerID
	}
	practice := false
	for _, m := range c.Sessions {
		practice = practice || m.Type == SessionPractice
		var capacity int32
		var kind string
		err := tx.QueryRow(ctx, "SELECT room_capacity, room_type FROM classrooms WHERE id=$1 FOR SHARE", m.Classroom).Scan(&capacity, &kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return setupError("unknown classroom")
		}
		if err != nil {
			return err
		}
		if capacity < c.Capacity {
			return setupError("classroom capacity is too small")
		}
		if m.Type == SessionPractice && kind != "COMPUTER_LAB" {
			return setupError("practice requires a computer lab")
		}
		var conflict bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(
   SELECT 1 FROM section_schedules m JOIN sections s ON s.id=m.section_id
   WHERE s.term_id=$1 AND s.id<>$2 AND s.publication_status<>'CLOSED'
    AND m.day_of_week=$3 AND m.start_period<=$4 AND m.end_period>=$5
    AND (m.classroom_id=$6 OR EXISTS(SELECT 1 FROM section_lecturers l WHERE l.section_id=s.id AND l.lecturer_id=ANY($7::bigint[]))))`,
			c.Term, id, m.Day, m.End, m.Start, m.Classroom, teachers).Scan(&conflict)
		if err != nil {
			return err
		}
		if conflict && c.Status != "CLOSED" {
			return errSetupConflict
		}
	}
	if lab != practice {
		return setupError("practice sessions are required exactly for courses with a lab")
	}
	return nil
}

func (s *Store) saveSection(ctx context.Context, id int64, c SectionSetup) (int64, error) {
	c.Code = strings.TrimSpace(c.Code)
	if c.Status == "" {
		c.Status = "PUBLISHED"
	}
	if err := c.validate(); err != nil {
		return 0, err
	}
	var primary int64
	for _, a := range c.Lecturers {
		if a.Role == TeachingPrimary {
			primary = a.LecturerID
		}
	}
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		if err := c.checkReferences(ctx, tx, id); err != nil {
			return err
		}
		// Project a non-selectable parent before the schedule events. The final
		// section event carries the complete schedule and requested visibility.
		if id == 0 {
			err := tx.QueryRow(ctx, `INSERT INTO sections(term_id,course_id,section_code,capacity,lecturer_id,program_track,cohort_year,is_cross_enrollment_allowed,publication_status)
    VALUES($1,$2,$3,$4,$5,$6,$7,$8,'DRAFT') RETURNING id`, c.Term, c.Course, c.Code, c.Capacity, primary, c.Track, c.Cohort, c.Cross).Scan(&id)
			if err != nil {
				return err
			}
		} else {
			var term, course int64
			if err := tx.QueryRow(ctx, "SELECT term_id,course_id FROM sections WHERE id=$1 FOR UPDATE", id).Scan(&term, &course); err != nil {
				return err
			}
			if term != c.Term || course != c.Course {
				return setupError("cannot move an existing section to another course or term")
			}
			if _, err := tx.Exec(ctx, "UPDATE sections SET publication_status='DRAFT' WHERE id=$1", id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "DELETE FROM section_schedules WHERE section_id=$1", id); err != nil {
				return err
			}
		}
		if err := replaceLecturers(ctx, tx, id, c.Lecturers); err != nil {
			return err
		}
		for _, m := range c.Sessions {
			if _, err := tx.Exec(ctx, `INSERT INTO section_schedules(section_id,classroom_id,session_type,day_of_week,start_period,end_period)
    VALUES($1,$2,$3,$4,$5,$6)`, id, m.Classroom, m.Type, m.Day, m.Start, m.End); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE sections SET section_code=$2,capacity=$3,program_track=$4,cohort_year=$5,is_cross_enrollment_allowed=$6,publication_status=$7 WHERE id=$1`, id, c.Code, c.Capacity, c.Track, c.Cohort, c.Cross, c.Status)
		return err
	})
	return id, err
}
