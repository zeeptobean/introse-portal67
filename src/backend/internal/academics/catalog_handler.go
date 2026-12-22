package academics

import (
	"net/http"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

func (h *Handler) Programs(w http.ResponseWriter, r *http.Request) {
	programs, err := h.service.Programs(r.Context())
	if err != nil {
		h.fail(w, r, "list programs", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, programs)
}

func (h *Handler) Classrooms(w http.ResponseWriter, r *http.Request) {
	classrooms, err := h.service.Classrooms(r.Context())
	if err != nil {
		h.fail(w, r, "list classrooms", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, classrooms)
}

// Courses accepts an optional literal substring q matched against code or name.
func (h *Handler) Courses(w http.ResponseWriter, r *http.Request) {
	courses, err := h.service.Courses(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		h.fail(w, r, "list courses", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, courses)
}

func (h *Handler) Lecturers(w http.ResponseWriter, r *http.Request) {
	lecturers, err := h.service.Lecturers(r.Context())
	if err != nil {
		h.fail(w, r, "list lecturers", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, lecturers)
}
