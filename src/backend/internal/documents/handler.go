package documents

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

// Handler exposes HTTP endpoints for student requests and their review.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) requestID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := httpx.ResolveID(r.Context(), r.PathValue("id"), h.service.store.requestByPublicID)
	if errors.Is(err, httpx.ErrInvalidID) {
		httpx.BadRequest(w, err.Error())
		return 0, false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrRequestNotFound
	}
	if err != nil {
		h.fail(w, r, "resolve request", err)
	}
	return id, err == nil
}

func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	var in SubmitInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	req, err := h.service.Submit(r.Context(), u, in)
	if err != nil {
		h.fail(w, r, "submit request", err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, req)
}

func (h *Handler) Mine(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	requests, err := h.service.Mine(r.Context(), u)
	if err != nil {
		h.fail(w, r, "list own requests", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, requests)
}

func (h *Handler) Queue(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	requests, err := h.service.Queue(r.Context(), u)
	if err != nil {
		h.fail(w, r, "list request queue", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, requests)
}

// List accepts an optional status query parameter.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	var status *Status
	if raw := r.URL.Query().Get("status"); raw != "" {
		st := Status(raw)
		status = &st
	}
	u, _ := auth.UserFromContext(r.Context())
	requests, err := h.service.List(r.Context(), u, status)
	if err != nil {
		h.fail(w, r, "list requests", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, requests)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	req, err := h.service.Get(r.Context(), u, id)
	if err != nil {
		h.fail(w, r, "get request", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, req)
}

func (h *Handler) Revise(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	var in ReviseInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	req, err := h.service.Revise(r.Context(), u, id, in)
	if err != nil {
		h.fail(w, r, "revise request", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, req)
}

func (h *Handler) Review(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requestID(w, r)
	if !ok {
		return
	}
	var in ReviewInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	req, err := h.service.Review(r.Context(), u, id, in)
	if err != nil {
		h.fail(w, r, "review request", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, req)
}

// fail maps service errors to HTTP responses.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, action string, err error) {
	var validationErr *ValidationError
	var conflict *ConflictError
	switch {
	case errors.As(err, &validationErr):
		httpx.BadRequest(w, validationErr.Error())
	case errors.Is(err, ErrRequestNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.As(err, &conflict):
		httpx.WriteJSON(w, http.StatusConflict, map[string]any{
			"error": conflict.Message, "status": conflict.Current, "version": conflict.Version,
		})
	case errors.Is(err, ErrForbidden):
		httpx.PermissionDenied(w)
	default:
		slog.ErrorContext(r.Context(), action, "error", err)
		httpx.InternalError(w)
	}
}
