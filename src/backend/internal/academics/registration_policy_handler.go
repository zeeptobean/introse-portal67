package academics

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

func (h *Handler) SetRegistrationWindow(w http.ResponseWriter, r *http.Request) {
	var in RegistrationWindow
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	if in.TermID <= 0 || in.Cohort < 2000 || in.Cohort > 2100 ||
		(in.Track != "STANDARD" && in.Track != "PROJECT_BASED") {
		httpx.BadRequest(w, "valid term_id, program_track and cohort_year are required")
		return
	}
	if in.OpensAt.IsZero() || !in.OpensAt.Before(in.ClosesAt) ||
		in.DropDeadline.Before(in.OpensAt) || in.DropDeadline.After(in.ClosesAt) {
		httpx.BadRequest(w, "opens_at must precede closes_at and drop_deadline must fall within the window")
		return
	}
	if !slices.Contains([]string{"SCHEDULED", "OPEN", "SUSPENDED", "CLOSED"}, in.Status) {
		httpx.BadRequest(w, "status must be a window status")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	if err := h.service.store.setRegistrationWindow(r.Context(), u.ID, in); err != nil {
		if errors.Is(err, errWindowConflict) {
			httpx.Error(w, http.StatusConflict, err.Error())
			return
		}
		var constraint *pgconn.PgError
		if errors.As(err, &constraint) && constraint.Code == "23503" {
			httpx.Error(w, http.StatusNotFound, "term not found")
			return
		}
		h.fail(w, r, "save registration window", err)
		return
	}
	in.Version++
	httpx.WriteJSON(w, http.StatusOK, in)
}

func (h *Handler) RegistrationWindows(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	var studentID int64
	if u.Role == auth.RoleStudent {
		studentID = u.ID
	}
	windows, err := h.service.store.registrationWindows(r.Context(), studentID, termID)
	if err != nil {
		h.fail(w, r, "list windows", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, windows)
}

func (h *Handler) PreviewRegistration(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	out, err := h.service.PreviewRegistration(r.Context(), u.ID, id)
	if err != nil {
		h.fail(w, r, "preview registration", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) SubmitPetition(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		Purpose string `json:"purpose"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	in.Purpose = strings.TrimSpace(in.Purpose)
	if in.Purpose == "" || utf8.RuneCountInString(in.Purpose) > 1000 {
		httpx.BadRequest(w, "purpose must contain 1 to 1000 characters")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	p, err := h.service.store.submitPetition(r.Context(), u.ID, id, in.Purpose)
	if err != nil {
		h.fail(w, r, "submit cross-registration petition", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, struct {
		CrossRegistrationPetition
		Warning string `json:"warning"`
	}{p, "Cross-registration may require tuition settlement."})
}

func (h *Handler) ListPetitions(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var studentID int64
	if u.Role == auth.RoleStudent {
		studentID = u.ID
	}
	petitions, err := h.service.store.listPetitions(r.Context(), studentID)
	if err != nil {
		h.fail(w, r, "list cross-registration petitions", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, petitions)
}

func (h *Handler) ReviewPetition(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	studentID, err := strconv.ParseInt(r.PathValue("student_id"), 10, 64)
	if err != nil || studentID <= 0 {
		httpx.BadRequest(w, "invalid student_id")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	if in.Status != "APPROVED" && in.Status != "REJECTED" {
		httpx.BadRequest(w, "status must be APPROVED or REJECTED")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	p, err := h.service.store.reviewPetition(r.Context(), u.ID, studentID, id, in.Status)
	if err != nil {
		h.fail(w, r, "review cross-registration petition", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}
