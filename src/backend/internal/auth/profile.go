package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

// This data is only returned to its owner. It never enters token claims,
// the staff directory or the shared user projection.
type personalProfile struct {
	Version int               `json:"version"`
	Fields  map[string]string `json:"fields"`
	Hidden  []string          `json:"hidden"`
	Custom  []customField     `json:"custom"`
	Photo   string            `json:"photo"`
}

type customField struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Kind  string `json:"kind"`
}

func (p personalProfile) valid() bool {
	if p.Version < 0 || p.Fields == nil || p.Custom == nil || p.Hidden == nil || len(p.Custom) > 20 || len(p.Hidden) > 7 {
		return false
	}
	allowed := map[string]bool{"phone": true, "personal_email": true, "current_address": true, "permanent_address": true, "emergency_contact": true, "ethnicity": true, "religion": true}
	for k, v := range p.Fields {
		if !allowed[k] || utf8.RuneCountInString(v) > 300 {
			return false
		}
		if k == "personal_email" && v != "" {
			addr, err := mail.ParseAddress(v)
			if err != nil || addr.Address != v {
				return false
			}
		}
	}
	for _, name := range p.Hidden {
		if !allowed[name] {
			return false
		}
	}
	labels := map[string]bool{}
	for _, c := range p.Custom {
		key := strings.ToLower(strings.TrimSpace(c.Label))
		if key == "" || labels[key] || utf8.RuneCountInString(c.Label) > 50 || strings.TrimSpace(c.Value) == "" || utf8.RuneCountInString(c.Value) > 300 || (c.Kind != "text" && c.Kind != "link") {
			return false
		}
		labels[key] = true
	}
	if p.Photo == "" {
		return true
	}
	header, encoded, ok := strings.Cut(p.Photo, ",")
	if !ok || len(encoded) > 700000 {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > 512*1024 {
		return false
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || header != "data:image/"+format+";base64" || cfg.Width > 2048 || cfg.Height > 2048 {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}

func (s *Store) profile(ctx context.Context, id int64) (personalProfile, error) {
	var p personalProfile
	err := s.db.QueryRow(ctx, "SELECT details FROM personal_profiles WHERE user_id=$1", id).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return personalProfile{Fields: map[string]string{}, Custom: []customField{}, Hidden: []string{}}, nil
	}
	return p, err
}

func (s *Store) saveProfile(ctx context.Context, id int64, p personalProfile) (personalProfile, error) {
	p.Version++
	var saved personalProfile
	var err error
	if p.Version == 1 {
		err = s.db.QueryRow(ctx, "INSERT INTO personal_profiles(user_id,version,details) VALUES ($1,1,$2) ON CONFLICT DO NOTHING RETURNING details", id, p).Scan(&saved)
	} else {
		err = s.db.QueryRow(ctx, "UPDATE personal_profiles SET version=version+1,details=$2 WHERE user_id=$1 AND version=$3 RETURNING details", id, p, p.Version-1).Scan(&saved)
	}
	return saved, err
}

func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.NotLoggedIn(w)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var p personalProfile
	var err error
	if r.Method == http.MethodPut {
		if httpx.DecodeJSON(w, r, &p) != nil || !p.valid() {
			httpx.BadRequest(w, "Check the profile fields and photo format.")
			return
		}
		p, err = h.service.store.saveProfile(r.Context(), u.ID, p)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, http.StatusConflict, "Profile changed. Reload before saving again.")
			return
		}
	} else {
		p, err = h.service.store.profile(r.Context(), u.ID)
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}
