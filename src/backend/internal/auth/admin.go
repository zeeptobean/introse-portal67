package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/dbx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

type securitySettings struct {
	MinLength       int   `json:"min_password_length"`
	RequireDigit    *bool `json:"require_digit"`
	IdentifierLimit int   `json:"identifier_limit"`
	IPLimit         int   `json:"ip_limit"`
}

type settingsReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func settings(ctx context.Context, db settingsReader) (securitySettings, error) {
	var s securitySettings
	err := db.QueryRow(ctx, "SELECT min_password_length,require_digit,identifier_limit,ip_limit FROM security_settings").Scan(&s.MinLength, &s.RequireDigit, &s.IdentifierLimit, &s.IPLimit)
	return s, err
}

var errPasswordPolicy = errors.New("password does not meet the configured length or digit requirement")

// Check the current policy under the same lock as security setting changes.
func (h *Handler) passwordHash(ctx context.Context, tx pgx.Tx, pw string) (string, error) {
	s, err := settings(ctx, tx)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(strings.TrimSpace(pw)) < s.MinLength || len(pw) > 1024 || (*s.RequireDigit && strings.IndexFunc(pw, unicode.IsDigit) < 0) {
		return "", errPasswordPolicy
	}
	return h.service.hasher.create(ctx, pw)
}

type accountInput struct {
	Name   string        `json:"full_name"`
	Email  string        `json:"email"`
	Role   Role          `json:"role"`
	Track  *ProgramTrack `json:"program_track"`
	Cohort *int16        `json:"cohort"`
}

func (a *accountInput) valid() bool {
	a.Name = strings.TrimSpace(a.Name)
	a.Email = strings.ToLower(strings.TrimSpace(a.Email))
	addr, err := mail.ParseAddress(a.Email)
	if err != nil || addr.Address != a.Email || len(a.Email) > 254 || a.Name == "" || utf8.RuneCountInString(a.Name) > 200 || !a.Role.Valid() {
		return false
	}
	if a.Role != RoleStudent {
		return a.Track == nil && a.Cohort == nil
	}
	return a.Track != nil && (*a.Track == TrackStandard || *a.Track == TrackProjectBased) && a.Cohort != nil && *a.Cohort >= 2000 && *a.Cohort <= 2100
}

var errStale = errors.New("account has changed")

type adminChange struct {
	action, target string
	details        any
}

func (h *Handler) change(w http.ResponseWriter, r *http.Request, status int, apply func(pgx.Tx) (adminChange, error)) {
	ctx := r.Context()
	actor, _ := UserFromContext(ctx)
	var change adminChange
	err := pgx.BeginFunc(ctx, h.service.store.db, func(tx pgx.Tx) error {
		// Serialize rare administrative changes. Recheck authority after waiting,
		// including when a different administrator has revoked this session.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(67220002)"); err != nil {
			return err
		}
		var allowed bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM users WHERE id=$1 AND role='SYSTEM_ADMIN' AND is_active AND version=$2)", actor.ID, actor.tokenVersion).Scan(&allowed); err != nil {
			return err
		}
		if !allowed {
			return ErrInactive
		}
		var err error
		change, err = apply(tx)
		if err != nil {
			return err
		}
		return audit(ctx, tx, r, actor.ID, change.action, change.target, status, change.details)
	})
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		httpx.WriteJSON(w, status, map[string]string{"target": change.target, "action": change.action})
	case errors.Is(err, ErrInactive):
		httpx.PermissionDenied(w)
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, 404, "account not found")
	case errors.Is(err, errPasswordPolicy):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, errStale):
		httpx.Error(w, 409, err.Error())
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		httpx.Error(w, 409, "identifier or email already in use")
	default:
		httpx.InternalError(w)
	}
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		accountInput
		Identifier string `json:"institutional_id"`
		Birth      string `json:"date_of_birth"`
		Password   string `json:"password"`
	}
	if httpx.DecodeJSON(w, r, &in) != nil {
		httpx.BadRequest(w, "invalid account")
		return
	}
	in.Identifier = NormalizeIdentifier(in.Identifier)
	date, err := time.Parse(time.DateOnly, in.Birth)
	if err != nil || date.Year() < 1 || date.After(time.Now()) || !in.valid() || in.Identifier == "" || strings.Contains(in.Identifier, "@") || len(in.Identifier) > 30 || strings.IndexFunc(in.Identifier, unicode.IsSpace) >= 0 {
		httpx.BadRequest(w, "invalid account details or student track and cohort")
		return
	}
	h.change(w, r, 201, func(tx pgx.Tx) (adminChange, error) {
		hash, err := h.passwordHash(r.Context(), tx, in.Password)
		if err != nil {
			return adminChange{}, err
		}
		var id string
		err = tx.QueryRow(r.Context(), `INSERT INTO users(institutional_id,email,full_name,date_of_birth,role,program_track,cohort_year,password_hash)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id::text`, in.Identifier, in.Email, in.Name, date, in.Role, in.Track, in.Cohort, hash).Scan(&id)
		return adminChange{"account.created", id, in.Role}, err
	})
}

// Replace the editable profile, reset credentials or revoke all sessions.
// An administrator cannot change their own role or disable themselves.
func (h *Handler) ManageAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	actor, _ := UserFromContext(r.Context())
	var in struct {
		accountInput
		Active  *bool `json:"is_active"`
		Version int64 `json:"version"`
	}
	var password string
	action := "sessions.revoked"
	switch r.Pattern {
	case "PUT /api/admin/accounts/{id}":
		if httpx.DecodeJSON(w, r, &in) != nil || !in.valid() || in.Active == nil || in.Version <= 0 {
			httpx.BadRequest(w, "complete account profile, version and is_active required")
			return
		}
		if actor.ID == id && (!*in.Active || in.Role != RoleSystemAdmin) {
			httpx.PermissionDenied(w)
			return
		}
		action = "account.updated"
	case "PUT /api/admin/accounts/{id}/password":
		var input struct {
			Password string `json:"password"`
			Version  int64  `json:"version"`
		}
		if httpx.DecodeJSON(w, r, &input) != nil || input.Version <= 0 {
			httpx.BadRequest(w, "password and version required")
			return
		}
		in.Version = input.Version
		password = input.Password
		action = "credentials.reset"
	}
	ctx := r.Context()
	h.change(w, r, 200, func(tx pgx.Tx) (adminChange, error) {
		var oldRole Role
		var oldActive bool
		var version int64
		if err := tx.QueryRow(ctx, "SELECT role,is_active,version FROM users WHERE id=$1 FOR UPDATE", id).Scan(&oldRole, &oldActive, &version); err != nil {
			return adminChange{}, err
		}
		if in.Version != 0 && version != in.Version {
			return adminChange{}, errStale
		}
		info := map[string]any{"previous_role": oldRole, "previous_active": oldActive}
		var err error
		if action == "account.updated" {
			info["role"], info["active"] = in.Role, *in.Active
			err = tx.QueryRow(ctx, `UPDATE users SET full_name=$2,email=$3,role=$4,is_active=$5,program_track=$6,cohort_year=$7,security_revision=security_revision+1 WHERE id=$1 RETURNING version`, id, in.Name, in.Email, in.Role, *in.Active, in.Track, in.Cohort).Scan(&version)
		} else {
			var hash string
			if action == "credentials.reset" {
				hash, err = h.passwordHash(ctx, tx, password)
				if err != nil {
					return adminChange{}, err
				}
			}
			err = tx.QueryRow(ctx, `UPDATE users SET password_hash=coalesce(nullif($2,''),password_hash),security_revision=security_revision+1 WHERE id=$1 RETURNING version`, id, hash).Scan(&version)
		}
		if err != nil {
			return adminChange{}, err
		}
		if _, err = tx.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", id); err != nil {
			return adminChange{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO portal67_security.revocations VALUES($1,$2)
 ON CONFLICT(user_id) DO UPDATE SET min_version=excluded.min_version`, id, version)
		return adminChange{action, strconv.FormatInt(id, 10), info}, err
	})
}

func (h *Handler) AdminRead(w http.ResponseWriter, r *http.Request) {
	db := h.service.store.db
	ctx := r.Context()
	q := r.URL.Query()
	cursor, ok := httpx.QueryID(w, r, "before")
	if !ok {
		return
	}
	var body json.RawMessage
	var err error
	switch r.Pattern {
	case "GET /api/admin/accounts":
		err = db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(x ORDER BY n DESC),'[]') FROM (
 SELECT id n,jsonb_build_object('id',id::text,'public_id',public_id,'institutional_id',institutional_id,'email',email,'full_name',full_name,'role',role,'is_active',is_active,'program_track',program_track,'cohort',cohort_year,'version',version) x
 FROM users WHERE ($1::bigint IS NULL OR id<$1) AND (institutional_id ILIKE $2 OR email ILIKE $2 OR full_name ILIKE $2)
 ORDER BY id DESC LIMIT 100) items`, cursor, dbx.ContainsPattern(q.Get("q"))).Scan(&body)
	case "GET /api/admin/audit":
		actor, ok := httpx.QueryID(w, r, "actor_id")
		if !ok {
			return
		}
		err = db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(x ORDER BY n DESC),'[]') FROM (
 SELECT id n,to_jsonb(a)||jsonb_build_object('id',id::text,'actor_id',actor_id::text) x FROM portal67_security.audit a
 WHERE ($1::bigint IS NULL OR id<$1) AND ($2::bigint IS NULL OR actor_id=$2) AND ($3='' OR action=$3)
 ORDER BY id DESC LIMIT 100) items`, cursor, actor, q.Get("action")).Scan(&body)
	case "GET /api/admin/policies":
		err = db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(p ORDER BY role,service,operation),'[]') FROM portal67_security.restrictions p`).Scan(&body)
	case "GET /api/admin/security":
		var current securitySettings
		current, err = settings(ctx, db)
		if err == nil {
			httpx.WriteJSON(w, 200, current)
			return
		}
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, 200, body)
}

func (h *Handler) Policy(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Role       Role   `json:"role"`
		Service    string `json:"service"`
		Operation  string `json:"operation"`
		Restricted *bool  `json:"restricted"`
	}
	if httpx.DecodeJSON(w, r, &in) != nil || !in.Role.Valid() || in.Role == RoleSystemAdmin || in.Restricted == nil ||
		!slices.Contains([]string{"read", "write"}, in.Operation) || len(routing.Routes[in.Service]) == 0 ||
		(in.Service == "identity" && in.Operation != "read") {
		httpx.BadRequest(w, "invalid role, service, operation or restriction")
		return
	}
	h.change(w, r, 200, func(tx pgx.Tx) (adminChange, error) {
		sql := "DELETE FROM portal67_security.restrictions WHERE role=$1 AND service=$2 AND operation=$3"
		if *in.Restricted {
			sql = "INSERT INTO portal67_security.restrictions VALUES($1,$2,$3) ON CONFLICT DO NOTHING"
		}
		_, err := tx.Exec(r.Context(), sql, in.Role, in.Service, in.Operation)
		return adminChange{"policy.updated", string(in.Role), in}, err
	})
}

func (h *Handler) Security(w http.ResponseWriter, r *http.Request) {
	var s securitySettings
	if httpx.DecodeJSON(w, r, &s) != nil || s.MinLength < 12 || s.MinLength > 128 || s.RequireDigit == nil || s.IdentifierLimit < 1 || s.IdentifierLimit > loginAttemptsPerIdentifier || s.IPLimit < 1 || s.IPLimit > loginAttemptsPerIP {
		httpx.BadRequest(w, "invalid password or login limits")
		return
	}
	h.change(w, r, 200, func(tx pgx.Tx) (adminChange, error) {
		_, err := tx.Exec(r.Context(), "UPDATE security_settings SET min_password_length=$1,require_digit=$2,identifier_limit=$3,ip_limit=$4", s.MinLength, *s.RequireDigit, s.IdentifierLimit, s.IPLimit)
		return adminChange{"security.updated", "login", s}, err
	})
}
