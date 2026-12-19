package academics

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/singleflight"
)

// Service owns business rules and transaction boundaries for course registration, scheduling, and academic results.
type Service struct {
	store *Store
	// seats is the seat engine of the registration service. Without one,
	// registrations commit synchronously.
	seats     SeatEngine
	seatLoads singleflight.Group
	now       func() time.Time
}

func NewService(store *Store) *Service {
	return &Service{store: store, now: time.Now}
}

// WithSeats makes registrations claim seats in the engine and leave
// persistence to the write-behind worker (ADR-007).
func (s *Service) WithSeats(engine SeatEngine) *Service {
	s.seats = engine
	return s
}

func (s *Service) Terms(ctx context.Context) ([]Term, error) {
	return s.store.listTerms(ctx)
}

// Sections lists offered sections. studentID marks the student's own active
// enrollments and may be zero.
func (s *Service) Sections(ctx context.Context, f SectionFilter, studentID int64) ([]Section, error) {
	sections, err := s.store.listSections(ctx, f, studentID, 0)
	if err != nil || s.seats == nil || len(sections) == 0 {
		return sections, err
	}
	ids := make([]int64, len(sections))
	for i, section := range sections {
		ids[i] = section.ID
	}
	taken, err := s.seats.Taken(ctx, ids)
	if err != nil {
		return nil, ErrSeatsUnavailable
	}
	for i := range sections {
		section := &sections[i]
		section.SeatsAvailable = max(section.Capacity-max(section.EnrolledCount, taken[section.ID]), 0)
	}
	return sections, nil
}

// LecturerSections lists the sections the lecturer is assigned to, with their
// teaching role on each.
func (s *Service) LecturerSections(ctx context.Context, lecturerID int64) ([]Section, error) {
	return s.store.listSections(ctx, SectionFilter{}, 0, lecturerID)
}

// SectionLecturers lists the teaching staff of a section.
func (s *Service) SectionLecturers(ctx context.Context, sectionID int64) ([]SectionLecturer, error) {
	return s.store.sectionLecturers(ctx, sectionID)
}

// maxSectionLecturers bounds the teaching staff of one section.
const maxSectionLecturers = 20

// AssignLecturers replaces the teaching staff of a section: exactly one
// primary lecturer, plus any co-lecturers and teaching assistants. Changing
// the primary lecturer also changes the section's lecturer. A former primary
// lecturer who is not in the new list loses access to the section.
func (s *Service) AssignLecturers(ctx context.Context, sectionID int64, staff []LecturerAssignment) ([]SectionLecturer, error) {
	if err := validateLecturers(staff); err != nil {
		return nil, err
	}
	if err := s.store.assignLecturers(ctx, sectionID, staff); err != nil {
		return nil, err
	}
	return s.store.sectionLecturers(ctx, sectionID)
}

func (s *Service) Enrollments(ctx context.Context, studentID int64, termID *int64) ([]Enrollment, error) {
	return s.store.studentEnrollments(ctx, studentID, termID)
}

// Timetable returns the schedules of the student's active enrollments and
// marks schedules that overlap each other.
func (s *Service) Timetable(ctx context.Context, studentID int64, termID *int64) ([]TimetableEntry, error) {
	entries, err := s.store.timetable(ctx, studentID, termID)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].ConflictsWith = []string{}
	}
	for i := range entries {
		for j := i + 1; j < len(entries); j++ {
			a, b := &entries[i], &entries[j]
			if a.SectionID == b.SectionID || !schedulesOverlap(a, b) {
				continue
			}
			a.ConflictsWith = append(a.ConflictsWith, strconv.FormatInt(b.ID, 10))
			b.ConflictsWith = append(b.ConflictsWith, strconv.FormatInt(a.ID, 10))
		}
	}
	return entries, nil
}

// schedulesOverlap applies the weekly clash rule: same day, a shared period,
// and term dates that share at least one occurrence of that day.
func schedulesOverlap(a, b *TimetableEntry) bool {
	if a.DayOfWeek != b.DayOfWeek || a.StartPeriod > b.EndPeriod || b.StartPeriod > a.EndPeriod {
		return false
	}
	from := max(a.Term.StartsOn, b.Term.StartsOn)
	to := min(a.Term.EndsOn, b.Term.EndsOn)
	start, err1 := time.Parse(time.DateOnly, from)
	end, err2 := time.Parse(time.DateOnly, to)
	if err1 != nil || err2 != nil || end.Before(start) {
		return false
	}
	for d := start; !d.After(end) && d.Sub(start) < 7*24*time.Hour; d = d.AddDate(0, 0, 1) {
		if dayOfWeek(d) == a.DayOfWeek {
			return true
		}
	}
	return false
}

// dayOfWeek numbers days as PA3 does: 2 is Monday and 8 is Sunday.
func dayOfWeek(t time.Time) int16 {
	if t.Weekday() == time.Sunday {
		return 8
	}
	return int16(t.Weekday()) + 1
}

// Exams returns the exams of the student's active enrollments and marks
// exams whose times overlap.
func (s *Service) Exams(ctx context.Context, studentID int64, termID *int64) ([]ExamEntry, error) {
	exams, err := s.store.exams(ctx, studentID, termID)
	if err != nil {
		return nil, err
	}
	for i := range exams {
		exams[i].ConflictsWith = []string{}
	}
	for i := range exams {
		for j := i + 1; j < len(exams); j++ {
			a, b := &exams[i], &exams[j]
			if a.StartsAt.Before(b.EndsAt) && b.StartsAt.Before(a.EndsAt) {
				a.ConflictsWith = append(a.ConflictsWith, strconv.FormatInt(b.ID, 10))
				b.ConflictsWith = append(b.ConflictsWith, strconv.FormatInt(a.ID, 10))
			}
		}
	}
	return exams, nil
}

// Results retains attempts in their own terms and uses the best graded
// attempt per course for cumulative GPA (BR-11).
func (s *Service) Results(ctx context.Context, studentID int64) (Results, error) {
	rows, err := s.store.results(ctx, studentID)
	if err != nil {
		return Results{}, err
	}
	return summarizeResults(rows), nil
}

func summarizeResults(rows []CourseResult) Results {
	out := Results{Terms: []TermResults{}}
	var termPoints []float64
	best := make(map[int64]int)
	for _, r := range rows {
		if len(out.Terms) == 0 || out.Terms[len(out.Terms)-1].Term.ID != r.Term.ID {
			out.Terms = append(out.Terms, TermResults{Term: r.Term, Courses: []CourseResult{}})
			termPoints = append(termPoints, 0)
		}
		tr := &out.Terms[len(out.Terms)-1]
		r.ConversionMissing = r.Score != nil && r.GradePoints == nil
		tr.Courses = append(tr.Courses, r)
		if r.Score != nil {
			tr.GradedCredits += int(r.Course.Credits)
			if r.ConversionMissing {
				tr.ConversionMissing = true
				continue
			}
			if *r.GradePoints > 0 {
				tr.EarnedCredits += int(r.Course.Credits)
			}
			points := *r.GradePoints * float64(r.Course.Credits)
			termPoints[len(termPoints)-1] += points
		}
	}
	for i := range out.Terms {
		if !out.Terms[i].ConversionMissing {
			out.Terms[i].GPA = gpa(termPoints[i], out.Terms[i].GradedCredits)
		}
	}
	for i, r := range rows {
		// Pick the best raw attempt before considering conversion availability (UC-09 E2).
		if r.Score == nil {
			continue
		}
		prior, ok := best[r.Course.ID]
		if !ok || *rows[prior].Score < *r.Score {
			best[r.Course.ID] = i
		}
	}
	var totalPoints float64
	for i, r := range rows {
		if selected, ok := best[r.Course.ID]; ok && i == selected {
			out.GradedCredits += int(r.Course.Credits)
			if r.GradePoints == nil {
				out.ConversionMissing = true
				continue
			}
			if *r.GradePoints > 0 {
				out.EarnedCredits += int(r.Course.Credits)
			}
			totalPoints += *r.GradePoints * float64(r.Course.Credits)
		}
	}
	if !out.ConversionMissing {
		out.CumulativeGPA = gpa(totalPoints, out.GradedCredits)
	}
	return out
}

func gpa(points float64, credits int) *float64 {
	if credits == 0 {
		return nil
	}
	v := math.Round(points/float64(credits)*100) / 100
	return &v
}

// Roster lists the students actively enrolled in a section the lecturer is
// assigned to.
func (s *Service) Roster(ctx context.Context, lecturerID, sectionID int64) ([]RosterEntry, error) {
	if err := s.checkLecturer(ctx, lecturerID, sectionID); err != nil {
		return nil, err
	}
	return s.store.roster(ctx, sectionID)
}

// GradeHistory lists every score saved in a section the lecturer is assigned
// to, oldest first.
func (s *Service) GradeHistory(ctx context.Context, lecturerID, sectionID int64) ([]GradeRevision, error) {
	if err := s.checkLecturer(ctx, lecturerID, sectionID); err != nil {
		return nil, err
	}
	return s.store.gradeHistory(ctx, sectionID)
}

// checkLecturer allows any teaching assignment on the section, including a
// teaching assistant's.
func (s *Service) checkLecturer(ctx context.Context, lecturerID, sectionID int64) error {
	role, err := s.store.teachingRole(ctx, sectionID, lecturerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSectionNotFound
	}
	if err != nil {
		return err
	}
	if role == nil {
		return ErrNotAssigned
	}
	return nil
}

// SaveGrades adapts the original total-score payload to a one-component
// draft. Only a primary submission followed by staff review can publish it.
func (s *Service) SaveGrades(ctx context.Context, lecturerID, sectionID int64, grades []GradeInput) ([]RosterEntry, error) {
	if len(grades) == 0 {
		return nil, &GradeInputError{Message: "at least one grade is required"}
	}
	ids := make([]int64, len(grades))
	for i, g := range grades {
		if g.EnrollmentID <= 0 {
			return nil, &GradeInputError{Message: fmt.Sprintf("grade %d: enrollment_id is required", i+1)}
		}
		if slices.Contains(ids[:i], g.EnrollmentID) {
			return nil, &GradeInputError{Message: fmt.Sprintf("grade %d: duplicate enrollment %d", i+1, g.EnrollmentID)}
		}
		if err := validateScore(g.Score); err != nil {
			return nil, &GradeInputError{Message: fmt.Sprintf("grade %d: %v", i+1, err)}
		}
		ids[i] = g.EnrollmentID
	}

	err := s.store.withTx(ctx, func(tx pgx.Tx) error {
		if err := s.store.lockGradeSection(ctx, tx, sectionID); err != nil {
			return err
		}
		if err := s.lockTeacherSection(ctx, tx, sectionID, lecturerID, false); err != nil {
			return err
		}
		sheet, err := s.store.gradeSheet(ctx, tx, sectionID, true)
		switch {
		case errors.Is(err, ErrGradeSheetNotFound):
			// Existing published totals remain read-only until an approved
			// conversion policy is available.
			tag, err := tx.Exec(ctx, `
				INSERT INTO grade_sheets (section_id, total_only)
				SELECT $1, true WHERE NOT EXISTS (
					SELECT 1 FROM grades g JOIN enrollments e ON e.id = g.enrollment_id WHERE e.section_id = $1)`, sectionID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrGradeSheetFinalized
			}
			if _, err := tx.Exec(ctx, `INSERT INTO grade_components (section_id, name, weight_basis_points)
				VALUES ($1, 'Total', 10000)`, sectionID); err != nil {
				return err
			}
		case err != nil:
			return err
		case sheet.Status == sheetFinalized:
			return ErrGradeSheetFinalized
		case !sheet.totalOnly:
			return ErrGradeSheetManaged
		case sheet.Status != sheetDraft:
			return ErrGradeSheetConflict
		}
		scores := make([]ComponentScore, len(grades))
		for i, grade := range grades {
			scores[i] = ComponentScore{EnrollmentID: grade.EnrollmentID, Component: "Total", Score: grade.Score}
		}
		_, err = saveDraftScores(ctx, tx, sectionID, lecturerID, scores)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.store.roster(ctx, sectionID)
}

func validateScore(score float64) error {
	if math.IsNaN(score) || score < 0 || score > 10 {
		return errors.New("score must be between 0 and 10")
	}
	// BR-09: one decimal place.
	if score != math.Round(score*10)/10 {
		return errors.New("score must have at most one decimal place")
	}
	return nil
}

// checkRegistrationWindow allows registration changes from the opening time
// up to, but not including, the closing time.
func checkRegistrationWindow(sec lockedSection, now time.Time) error {
	if now.Before(sec.RegistrationOpensAt) {
		return ErrRegistrationNotOpen
	}
	if !now.Before(sec.RegistrationClosesAt) {
		return ErrRegistrationClosed
	}
	return nil
}

func validateLecturers(staff []LecturerAssignment) error {
	if len(staff) == 0 {
		return &AssignmentError{Message: "at least one lecturer is required"}
	}
	if len(staff) > maxSectionLecturers {
		return &AssignmentError{Message: fmt.Sprintf("a section has at most %d lecturers", maxSectionLecturers)}
	}
	primaries := 0
	seen := make(map[int64]bool, len(staff))
	for i, a := range staff {
		if a.LecturerID <= 0 {
			return &AssignmentError{Message: fmt.Sprintf("lecturer %d: lecturer_id is required", i+1)}
		}
		if !a.Role.valid() {
			return &AssignmentError{Message: fmt.Sprintf("lecturer %d: role must be PRIMARY, CO_LECTURER or TA", i+1)}
		}
		if seen[a.LecturerID] {
			return &AssignmentError{Message: fmt.Sprintf("lecturer %d: lecturer %d is listed twice", i+1, a.LecturerID)}
		}
		seen[a.LecturerID] = true
		if a.Role == TeachingPrimary {
			primaries++
		}
	}
	if primaries != 1 {
		return &AssignmentError{Message: "exactly one lecturer must be PRIMARY"}
	}
	return nil
}
