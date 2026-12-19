// Package announcement publishes Markdown as plain source. Clients must sanitize rendered HTML.
package announcement

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

type Handler struct{ Pool *pgxpool.Pool }

type Content struct {
	Title    string `json:"title"`
	Body     string `json:"body_markdown"`
	Audience string `json:"audience_type"`
	Program  *int64 `json:"program_id,string,omitempty"`
	Faculty  *int64 `json:"faculty_id,string,omitempty"`
}

type Item struct {
	Content
	ID        string    `json:"id"`
	Author    int64     `json:"author_id,string"`
	Published time.Time `json:"published_at"`
}

func (c Content) valid() bool {
	if c.Title == "" || utf8.RuneCountInString(c.Title) > 200 || strings.TrimSpace(c.Body) == "" || strings.ContainsRune(c.Title+c.Body, 0) {
		return false
	}
	switch c.Audience {
	case "GLOBAL":
		return c.Program == nil && c.Faculty == nil
	case "PROGRAM":
		return c.Program != nil && *c.Program > 0 && c.Faculty == nil
	case "FACULTY":
		return c.Faculty != nil && *c.Faculty > 0 && c.Program == nil
	}
	return false
}

func (h Handler) publish(ctx context.Context, item *Item) error {
	return h.Pool.QueryRow(ctx, `
		INSERT INTO announcements(author_id,title,body_markdown,audience_type,program_id,faculty_id)
		SELECT $1,$2,$3,$4,$5::bigint,$6::bigint
		WHERE $4::text='GLOBAL' OR EXISTS (
			SELECT 1 FROM announcement_targets WHERE audience_type=$4 AND id=coalesce($5,$6))
		RETURNING id::text,published_at`, item.Author, item.Title, item.Body, item.Audience, item.Program, item.Faculty).Scan(&item.ID, &item.Published)
}

func (h Handler) Publish(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	item := Item{Author: user.ID}
	if err := httpx.DecodeJSON(w, r, &item.Content); err != nil {
		httpx.BadRequest(w, "invalid announcement")
		return
	}
	item.Title = strings.TrimSpace(item.Title)
	if !item.valid() {
		httpx.BadRequest(w, "provide a title, Markdown and exactly the target required by the audience")
		return
	}
	if err := h.publish(r.Context(), &item); errors.Is(err, pgx.ErrNoRows) {
		httpx.BadRequest(w, "unknown announcement audience")
		return
	} else if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
}

func (h Handler) Feed(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	rows, err := h.Pool.Query(r.Context(), `
		SELECT title,body_markdown,audience_type,program_id,faculty_id,id::text,author_id,published_at
		FROM announcements a
		WHERE audience_type='GLOBAL' OR author_id=$1 OR EXISTS (
			SELECT 1 FROM announcement_members m WHERE m.id=$1 AND
				(m.program_id=a.program_id OR m.faculty_id=a.faculty_id))
		ORDER BY published_at DESC,id DESC`, user.ID)
	if err != nil {
		httpx.InternalError(w)
		return
	}
	items, err := pgx.AppendRows([]Item{}, rows, pgx.RowToStructByPos[Item])
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

type audience struct {
	Type string `json:"audience_type"`
	ID   int64  `json:"id,string"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Audiences lists addressable groups without exposing any membership data.
func (h Handler) Audiences(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), "SELECT audience_type,id,code,name FROM announcement_targets ORDER BY audience_type,code")
	if err != nil {
		httpx.InternalError(w)
		return
	}
	targets, err := pgx.AppendRows([]audience{}, rows, pgx.RowToStructByPos[audience])
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, targets)
}
