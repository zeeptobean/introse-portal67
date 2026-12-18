package academics

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

// Handler exposes HTTP endpoints for course registration, scheduling, and academic results.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListTerms(w http.ResponseWriter, r *http.Request) {
	terms, err := h.service.Terms(r.Context())
	if err != nil {
		h.fail(w, r, "list terms", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, terms)
}

// ListSections accepts the optional query parameters term_id, kind
// (course or specialized_topic), and q (course code or name).
func (h *Handler) ListSections(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	f := SectionFilter{TermID: termID, Query: r.URL.Query().Get("q")}
	if k := CourseKind(r.URL.Query().Get("kind")); k != "" {
		if k != KindCourse && k != KindSpecializedTopic {
			httpx.BadRequest(w, "kind must be course or specialized_topic")
			return
		}
		f.Kind = &k
	}
	var studentID int64
	if u.Role == auth.RoleStudent {
		studentID = u.ID
	}
	sections, err := h.service.Sections(r.Context(), f, studentID)
	if err != nil {
		h.fail(w, r, "list sections", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sections)
}

type registerRequest struct {
	SectionID      int64  `json:"section_id,string"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Register answers 202 Accepted with the operation; poll
// GET /api/registration/operations/{id} until it settles.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in registerRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	if in.SectionID <= 0 {
		httpx.BadRequest(w, "section_id is required")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	op, err := h.service.Register(r.Context(), u.ID, in.SectionID, in.IdempotencyKey)
	if err != nil {
		h.fail(w, r, "register", err)
		return
	}
	w.Header().Set("Location", "/api/registration/operations/"+op.ID)
	httpx.WriteJSON(w, http.StatusAccepted, op)
}

func (h *Handler) Operation(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	op, err := h.service.Operation(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		h.fail(w, r, "read registration operation", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, op)
}

// Drop takes the section ID in the path.
func (h *Handler) Drop(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	e, err := h.service.Drop(r.Context(), u.ID, id)
	if err != nil {
		h.fail(w, r, "drop section", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, e)
}

func (h *Handler) Enrollments(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	enrollments, err := h.service.Enrollments(r.Context(), u.ID, termID)
	if err != nil {
		h.fail(w, r, "list enrollments", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, enrollments)
}

func (h *Handler) Timetable(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	entries, err := h.service.Timetable(r.Context(), u.ID, termID)
	if err != nil {
		h.fail(w, r, "list timetable", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, entries)
}

func (h *Handler) Exams(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	exams, err := h.service.Exams(r.Context(), u.ID, termID)
	if err != nil {
		h.fail(w, r, "list exams", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, exams)
}

func (h *Handler) Results(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	results, err := h.service.Results(r.Context(), u.ID)
	if err != nil {
		h.fail(w, r, "list results", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, results)
}

func (h *Handler) LecturerSections(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	sections, err := h.service.LecturerSections(r.Context(), u.ID)
	if err != nil {
		h.fail(w, r, "list lecturer sections", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sections)
}

// SectionLecturers lists a section's primary lecturer, co-lecturers and
// teaching assistants.
func (h *Handler) SectionLecturers(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	lecturers, err := h.service.SectionLecturers(r.Context(), id)
	if err != nil {
		h.fail(w, r, "list section lecturers", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, lecturers)
}

type assignLecturersRequest struct {
	Lecturers []LecturerAssignment `json:"lecturers"`
}

// AssignLecturers replaces a section's teaching staff.
func (h *Handler) AssignLecturers(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var in assignLecturersRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	lecturers, err := h.service.AssignLecturers(r.Context(), id, in.Lecturers)
	if err != nil {
		h.fail(w, r, "assign section lecturers", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, lecturers)
}

func (h *Handler) Roster(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	roster, err := h.service.Roster(r.Context(), u.ID, id)
	if err != nil {
		h.fail(w, r, "list roster", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, roster)
}

func (h *Handler) GradeHistory(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	history, err := h.service.GradeHistory(r.Context(), u.ID, id)
	if err != nil {
		h.fail(w, r, "list grade history", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, history)
}

type saveGradesRequest struct {
	Grades []struct {
		EnrollmentID int64           `json:"enrollment_id,string"`
		Score        json.RawMessage `json:"score"`
	} `json:"grades"`
}

// parseScore checks the original decimal before converting it to float64.
// Trailing zeros and JSON exponent notation do not add precision.
func parseScore(raw json.RawMessage) (float64, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, errors.New("score is required")
	}
	var score float64
	if err := json.Unmarshal(raw, &score); err != nil {
		return 0, errors.New("score must be a number between 0 and 10")
	}
	if score < 0 || score > 10 {
		return 0, errors.New("score must be between 0 and 10")
	}
	mantissa, exponent, _ := strings.Cut(strings.ToLower(string(raw)), "e")
	whole, fraction, _ := strings.Cut(strings.TrimPrefix(mantissa, "-"), ".")
	digits := whole + fraction
	significant := strings.TrimRight(digits, "0")
	if significant == "" {
		return 0, nil
	}
	var exp int64
	if exponent != "" {
		exp, _ = strconv.ParseInt(exponent, 10, 64) // Saturates on overflow.
	}
	if exp < int64(len(fraction)-(len(digits)-len(significant))-1) {
		return 0, errors.New("score must have at most one decimal place")
	}
	return score, nil
}

func (h *Handler) SaveGrades(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var in saveGradesRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	grades := make([]GradeInput, len(in.Grades))
	for i, entry := range in.Grades {
		score, err := parseScore(entry.Score)
		if err != nil {
			httpx.BadRequest(w, fmt.Sprintf("grade %d: %v", i+1, err))
			return
		}
		grades[i] = GradeInput{EnrollmentID: entry.EnrollmentID, Score: score}
	}
	u, _ := auth.UserFromContext(r.Context())
	roster, err := h.service.SaveGrades(r.Context(), u.ID, id, grades)
	if err != nil {
		h.fail(w, r, "save grades", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, roster)
}

// fail maps service errors to HTTP responses. A refused registration also
// carries its PA4 error code.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, action string, err error) {
	var gradeErr *GradeInputError
	var assignmentErr *AssignmentError
	code, _ := errorCode(err)
	switch {
	case errors.As(err, &gradeErr):
		httpx.BadRequest(w, gradeErr.Error())
	case errors.As(err, &assignmentErr):
		httpx.BadRequest(w, assignmentErr.Error())
	case errors.Is(err, ErrIdempotencyKey):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, ErrSectionNotFound), errors.Is(err, ErrEnrollmentNotFound), errors.Is(err, ErrOperationNotFound):
		writeError(w, http.StatusNotFound, code, err)
	case errors.Is(err, ErrNotStudent), errors.Is(err, ErrNotAssigned),
		errors.Is(err, ErrRegistrationNotOpen), errors.Is(err, ErrRegistrationClosed):
		// TC-12: outside the registration window the student may not act.
		writeError(w, http.StatusForbidden, code, err)
	case errors.Is(err, ErrAlreadyEnrolled), errors.Is(err, ErrCourseTaken), errors.Is(err, ErrSectionFull),
		errors.Is(err, ErrGradingClosed), errors.Is(err, ErrAlreadyCancelled), errors.Is(err, ErrAlreadyGraded),
		errors.Is(err, ErrIdempotencyReuse):
		writeError(w, http.StatusConflict, code, err)
	case errors.Is(err, ErrSeatsUnavailable):
		w.Header().Set("Retry-After", "1")
		httpx.Error(w, http.StatusServiceUnavailable, err.Error())
	default:
		slog.ErrorContext(r.Context(), action, "error", err)
		httpx.InternalError(w)
	}
}

func writeError(w http.ResponseWriter, status int, code string, err error) {
	if code == "" {
		httpx.Error(w, status, err.Error())
		return
	}
	httpx.WriteJSON(w, status, map[string]string{"error": err.Error(), "code": code})
}
