package academics

import (
	"bytes"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/term"
)

func TestCheckRegistrationWindow(t *testing.T) {
	opens := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	closes := time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC)
	sec := lockedSection{RegistrationOpensAt: opens, RegistrationClosesAt: closes}
	tests := []struct {
		now  time.Time
		want error
	}{
		{opens.Add(-time.Second), ErrRegistrationNotOpen},
		{opens, nil},
		{closes.Add(-time.Second), nil},
		{closes, ErrRegistrationClosed},
	}
	for _, tt := range tests {
		if got := checkRegistrationWindow(sec, tt.now); !errors.Is(got, tt.want) {
			t.Errorf("checkRegistrationWindow at %v = %v, want %v", tt.now, got, tt.want)
		}
	}
}

func TestValidateScore(t *testing.T) {
	for _, valid := range []float64{0, 0.1, 5.5, 8.2, 9.9, 10, 10.0} {
		if err := validateScore(valid); err != nil {
			t.Errorf("validateScore(%v) = %v, want nil", valid, err)
		}
	}
	for _, invalid := range []float64{-0.1, -1, 10.1, 11, math.NaN(), math.Inf(1), math.Inf(-1), 8.25, 8.125, 7.99, 0.01} {
		if err := validateScore(invalid); err == nil {
			t.Errorf("validateScore(%v) = nil, want error", invalid)
		}
	}
}

func TestGPA(t *testing.T) {
	if got := gpa(12, 0); got != nil {
		t.Fatalf("gpa(12, 0) = %v, want nil", *got)
	}
	tests := []struct {
		name    string
		points  float64
		credits int
		want    float64
	}{
		{"zero points", 0, 12, 0},
		{"exact integer", 30, 10, 3.0},
		{"round down", 10, 3, 3.33},
		{"round up", 20, 3, 6.67},
		{"half-up boundary", 0.05, 10, 0.01},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gpa(tt.points, tt.credits)
			if got == nil {
				t.Fatal("gpa() = nil, want non-nil")
			}
			if math.Abs(*got-tt.want) > 1e-9 {
				t.Fatalf("gpa(%v, %d) = %v, want %v", tt.points, tt.credits, *got, tt.want)
			}
		})
	}
}

func TestMeetingsOverlapAndISOWeekday(t *testing.T) {
	fallTerm := Term{Term: term.Term{StartsOn: "2026-09-07", EndsOn: "2027-01-17"}}
	springTerm := Term{Term: term.Term{StartsOn: "2026-02-02", EndsOn: "2026-06-28"}}
	// 2026-09-07 is Monday (weekday 1) through 2026-09-08 Tuesday (weekday 2).
	twoDayOverlap := Term{Term: term.Term{StartsOn: "2026-09-07", EndsOn: "2026-09-08"}}
	// 2026-09-13 is Sunday (isoWeekday 7).
	sundayOverlap := Term{Term: term.Term{StartsOn: "2026-09-13", EndsOn: "2026-09-14"}}

	if got := isoWeekday(time.Date(2026, 9, 13, 0, 0, 0, 0, time.UTC)); got != 7 {
		t.Fatalf("isoWeekday(Sunday) = %d, want 7", got)
	}
	if got := isoWeekday(time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)); got != 1 {
		t.Fatalf("isoWeekday(Monday) = %d, want 1", got)
	}

	tests := []struct {
		name string
		a, b TimetableEntry
		want bool
	}{
		{
			name: "overlapping weekday, time, and term",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "07:30", EndsAt: "09:30"}, Term: fallTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "09:00", EndsAt: "11:00"}, Term: fallTerm},
			want: true,
		},
		{
			name: "back-to-back does not overlap",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "07:30", EndsAt: "09:30"}, Term: fallTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "09:30", EndsAt: "11:30"}, Term: fallTerm},
			want: false,
		},
		{
			name: "different weekday",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "07:30", EndsAt: "09:30"}, Term: fallTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 2, StartsAt: "07:30", EndsAt: "09:30"}, Term: fallTerm},
			want: false,
		},
		{
			name: "disjoint terms",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "07:30", EndsAt: "09:30"}, Term: springTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "08:00", EndsAt: "10:00"}, Term: fallTerm},
			want: false,
		},
		{
			name: "short overlap without matching weekday",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 3, StartsAt: "07:30", EndsAt: "09:30"}, Term: fallTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 3, StartsAt: "08:00", EndsAt: "10:00"}, Term: twoDayOverlap},
			want: false,
		},
		{
			name: "sunday overlap",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 7, StartsAt: "08:00", EndsAt: "10:00"}, Term: fallTerm},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 7, StartsAt: "09:00", EndsAt: "11:00"}, Term: sundayOverlap},
			want: true,
		},
		{
			name: "malformed term date",
			a:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "08:00", EndsAt: "10:00"}, Term: Term{Term: term.Term{StartsOn: "bad", EndsOn: "2027-01-17"}}},
			b:    TimetableEntry{Meeting: Meeting{Weekday: 1, StartsAt: "08:00", EndsAt: "10:00"}, Term: fallTerm},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := meetingsOverlap(&tt.a, &tt.b); got != tt.want {
				t.Fatalf("meetingsOverlap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSaveGradesValidation(t *testing.T) {
	svc := NewService(nil)
	tests := []struct {
		name   string
		grades []GradeInput
		sub    string
	}{
		{"empty slice", nil, "at least one grade"},
		{"zero enrollment id", []GradeInput{{EnrollmentID: 0, Score: 8}}, "enrollment_id is required"},
		{"duplicate enrollment id", []GradeInput{{EnrollmentID: 10, Score: 8}, {EnrollmentID: 10, Score: 9}}, "duplicate enrollment"},
		{"negative score", []GradeInput{{EnrollmentID: 10, Score: -0.5}}, "between 0 and 10"},
		{"score above 10", []GradeInput{{EnrollmentID: 10, Score: 10.5}}, "between 0 and 10"},
		{"too many decimals", []GradeInput{{EnrollmentID: 10, Score: 8.25}}, "one decimal place"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.SaveGrades(t.Context(), 3, 4, tt.grades)
			var gErr *GradeInputError
			if !errors.As(err, &gErr) || !strings.Contains(gErr.Error(), tt.sub) {
				t.Fatalf("SaveGrades() error = %v, want *GradeInputError containing %q", err, tt.sub)
			}
		})
	}
}

func TestAcademicModelErrors(t *testing.T) {
	if got := (&GradeInputError{Message: "bad grade"}).Error(); got != "bad grade" {
		t.Errorf("GradeInputError.Error() = %q, want %q", got, "bad grade")
	}
}

func TestAcademicsHandlerValidationAndErrorMapping(t *testing.T) {
	h := NewHandler(NewService(nil))

	for _, tc := range []struct {
		name string
		req  func() *http.Request
		call func(http.ResponseWriter, *http.Request)
	}{
		{
			name: "ListSections invalid term_id",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/registration/sections?term_id=abc", nil)
			},
			call: h.ListSections,
		},
		{
			name: "ListSections invalid kind",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/registration/sections?kind=seminar", nil)
			},
			call: h.ListSections,
		},
		{
			name: "Register invalid JSON",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodPost, "/api/registration/sections/register", bytes.NewBufferString("{bad"))
			},
			call: h.Register,
		},
		{
			name: "Register missing section_id",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodPost, "/api/registration/sections/register", bytes.NewBufferString(`{"section_id":"0"}`))
			},
			call: h.Register,
		},
		{
			name: "Drop invalid id",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodDelete, "/api/registration/sections/bad", nil)
				r.SetPathValue("id", "bad")
				return r
			},
			call: h.Drop,
		},
		{
			name: "Enrollments invalid term_id",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/registration/me/enrollments?term_id=0", nil)
			},
			call: h.Enrollments,
		},
		{
			name: "Timetable invalid term_id",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/registration/me/timetable?term_id=bad", nil)
			},
			call: h.Timetable,
		},
		{
			name: "Exams invalid term_id",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/registration/me/exams?term_id=-1", nil)
			},
			call: h.Exams,
		},
		{
			name: "Roster invalid id",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodGet, "/api/grades/sections/bad/grades", nil)
				r.SetPathValue("id", "bad")
				return r
			},
			call: h.Roster,
		},
		{
			name: "GradeHistory invalid id",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodGet, "/api/grades/sections/bad/grade-history", nil)
				r.SetPathValue("id", "bad")
				return r
			},
			call: h.GradeHistory,
		},
		{
			name: "SaveGrades invalid id",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodPut, "/api/grades/sections/bad/grades", bytes.NewBufferString(`{}`))
				r.SetPathValue("id", "bad")
				return r
			},
			call: h.SaveGrades,
		},
		{
			name: "SaveGrades invalid JSON",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodPut, "/api/grades/sections/1/grades", bytes.NewBufferString("{bad"))
				r.SetPathValue("id", "1")
				return r
			},
			call: h.SaveGrades,
		},
		{
			name: "SaveGrades empty grades",
			req: func() *http.Request {
				r := httptest.NewRequest(http.MethodPut, "/api/grades/sections/1/grades", bytes.NewBufferString(`{"grades":[]}`))
				r.SetPathValue("id", "1")
				return r
			},
			call: h.SaveGrades,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.call(w, tc.req())
			if w.Code != http.StatusBadRequest {
				t.Fatalf("%s status = %d, want 400", tc.name, w.Code)
			}
		})
	}

	t.Run("fail error mapping", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			want int
		}{
			{&GradeInputError{Message: "invalid"}, http.StatusBadRequest},
			{ErrSectionNotFound, http.StatusNotFound},
			{ErrEnrollmentNotFound, http.StatusNotFound},
			{ErrNotStudent, http.StatusForbidden},
			{ErrNotAssigned, http.StatusForbidden},
			{ErrRegistrationNotOpen, http.StatusForbidden},
			{ErrRegistrationClosed, http.StatusForbidden},
			{ErrSectionFull, http.StatusConflict},
			{ErrAlreadyEnrolled, http.StatusConflict},
			{ErrCourseTaken, http.StatusConflict},
			{ErrAlreadyGraded, http.StatusConflict},
			{ErrOperationNotFound, http.StatusNotFound},
			{ErrIdempotencyKey, http.StatusBadRequest},
			{ErrSeatsUnavailable, http.StatusServiceUnavailable},
			{errors.New("db down"), http.StatusInternalServerError},
		} {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/api/registration/sections", nil)
			h.fail(w, r, "test", tc.err)
			if w.Code != tc.want {
				t.Errorf("fail(%v) status = %d, want %d", tc.err, w.Code, tc.want)
			}
			if code, ok := errorCode(tc.err); ok && !strings.Contains(w.Body.String(), `"code":"`+code+`"`) {
				t.Errorf("fail(%v) body = %s, want code %s", tc.err, w.Body, code)
			}
		}
	})
}
