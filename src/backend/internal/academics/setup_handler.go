package academics

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

func (h *Handler) SaveCourse(w http.ResponseWriter, r *http.Request) {
	saveSetup(h, w, r, h.service.store.saveCourse)
}

func (h *Handler) SaveClassroom(w http.ResponseWriter, r *http.Request) {
	saveSetup(h, w, r, h.service.store.saveRoom)
}

func (h *Handler) SaveSection(w http.ResponseWriter, r *http.Request) {
	saveSetup(h, w, r, h.service.store.saveSection)
}

func saveSetup[T any](h *Handler, w http.ResponseWriter, r *http.Request, save func(context.Context, int64, T) (int64, error)) {
	var id int64
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		var ok bool
		id, ok = httpx.PathID(w, r)
		if !ok {
			return
		}
		status = http.StatusOK
	}
	var in T
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid setup request")
		return
	}
	id, err := save(r.Context(), id, in)
	var input setupError
	var dbErr *pgconn.PgError
	switch {
	case err == nil:
		httpx.WriteJSON(w, status, map[string]string{"id": strconv.FormatInt(id, 10)})
	case errors.As(err, &input):
		httpx.BadRequest(w, input.Error())
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, 404, "catalog record not found")
	case errors.Is(err, errSetupConflict) || errors.As(err, &dbErr) && dbErr.Code == "23505":
		httpx.Error(w, 409, errSetupConflict.Error())
	case errors.As(err, &dbErr) && dbErr.Code == "23503":
		httpx.BadRequest(w, "unknown setup reference")
	default:
		h.fail(w, r, "save academic setup", err)
	}
}

type Department struct {
	ID      int64  `json:"id,string"`
	Code    string `json:"department_code"`
	Name    string `json:"department_name"`
	Faculty int64  `json:"faculty_id,string"`
}

func (s *Store) departments(ctx context.Context) ([]Department, error) {
	rows, err := s.db.Query(ctx, "SELECT id,department_code,department_name,faculty_id FROM departments ORDER BY department_code")
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]Department{}, rows, pgx.RowToStructByPos[Department])
}

func (h *Handler) Departments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.store.departments(r.Context())
	if err != nil {
		h.fail(w, r, "list departments", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rows)
}
