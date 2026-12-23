package auth

import (
	"context"
	"crypto/rsa"
	"errors"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

// Login attempts are limited per client IP and per institutional identifier.
// Successful logins clear the identifier's counter but still count against
// the IP.
const (
	loginWindow                = 15 * time.Minute
	loginAttemptsPerIP         = 30
	loginAttemptsPerIdentifier = 5
)

// Handler exposes HTTP endpoints for login, token refresh, logout, and
// account identity.
type Handler struct {
	Managed            bool
	service            *Service
	tokens             *Tokens
	verifier           *authn.Verifier
	loginByIP          *limiter
	loginByIdentifier  *limiter
	SharedLoginLimiter SharedLoginLimiter
}

type SharedLoginLimiter interface {
	Allow(ctx context.Context, bucket, key string, limit int, window time.Duration) (bool, time.Duration, error)
	Reset(ctx context.Context, bucket, key string)
}

// NewHandler issues access tokens with signer. Its protected endpoints accept
// tokens of signer and of any older keys still being rotated out.
func NewHandler(service *Service, signer *authn.Signer, olderKeys ...*rsa.PublicKey) (*Handler, error) {
	verifier, err := authn.NewVerifier(append([]*rsa.PublicKey{signer.PublicKey()}, olderKeys...)...)
	if err != nil {
		return nil, err
	}
	return &Handler{
		service:           service,
		tokens:            NewTokens(service.store, signer),
		verifier:          verifier,
		loginByIP:         newLimiter(loginAttemptsPerIP, loginWindow),
		loginByIdentifier: newLimiter(loginAttemptsPerIdentifier, loginWindow),
	}, nil
}

type loginRequest struct {
	// Identifier is the MSSV of a student or the MSCB of a lecturer or staff member.
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ipLimit, idLimit := loginAttemptsPerIP, loginAttemptsPerIdentifier
	var actor int64
	if h.Managed {
		s, err := settings(ctx, h.service.store.db)
		if err != nil {
			httpx.InternalError(w)
			return
		}
		ipLimit, idLimit = s.IPLimit, s.IdentifierLimit
		result := &statusWriter{w, 200}
		w = result
		defer func() { record(ctx, h.service.store.db, r, actor, "login", result.status) }()
	}
	if ok, retry := h.allowLogin(ctx, "ip", ClientIP(r), ipLimit, h.loginByIP); !ok {
		tooManyAttempts(w, retry)
		return
	}
	var in loginRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	if strings.TrimSpace(in.Identifier) == "" || in.Password == "" {
		httpx.BadRequest(w, "identifier and password are required")
		return
	}
	identifierKey := NormalizeIdentifier(in.Identifier)
	// The registered email and institutional ID share one failure budget.
	if strings.Contains(identifierKey, "@") {
		var key string
		if err := h.service.store.db.QueryRow(ctx,
			"SELECT coalesce((SELECT institutional_id FROM users WHERE email=lower($1)), $1)", identifierKey).Scan(&key); err != nil {
			httpx.InternalError(w)
			return
		}
		identifierKey = key
	}
	if ok, retry := h.allowLogin(ctx, "identifier", identifierKey, idLimit, h.loginByIdentifier); !ok {
		tooManyAttempts(w, retry)
		return
	}

	u, err := h.service.Authenticate(ctx, in.Identifier, in.Password)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Error(w, http.StatusUnauthorized, err.Error())
		return
	case errors.Is(err, ErrInactive):
		httpx.Error(w, http.StatusForbidden, ErrInvalidCredentials.Error())
		return
	case err != nil:
		slog.ErrorContext(ctx, "log in", "error", err)
		httpx.InternalError(w)
		return
	}
	h.loginByIdentifier.reset(identifierKey)
	if h.SharedLoginLimiter != nil {
		h.SharedLoginLimiter.Reset(ctx, "identifier", identifierKey)
	}

	actor = u.ID
	pair, err := h.tokens.Login(ctx, u.ID, u.tokenVersion)
	if errors.Is(err, ErrInvalidRefreshToken) {
		httpx.NotLoggedIn(w)
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "issue tokens", "error", err)
		httpx.InternalError(w)
		return
	}
	writeTokens(w, pair)
}

func (h *Handler) allowLogin(ctx context.Context, bucket, key string, limit int, local *limiter) (bool, time.Duration) {
	if h.SharedLoginLimiter != nil {
		allowed, retry, err := h.SharedLoginLimiter.Allow(ctx, bucket, key, limit, loginWindow)
		if err == nil {
			return allowed, retry
		}
	}
	return local.allowLimit(key, limit)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Refresh exchanges a refresh token for a new access and refresh token.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in refreshRequest
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	pair, err := h.tokens.Refresh(ctx, in.RefreshToken)
	if errors.Is(err, ErrInvalidRefreshToken) {
		httpx.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "refresh tokens", "error", err)
		httpx.InternalError(w)
		return
	}
	writeTokens(w, pair)
}

func writeTokens(w http.ResponseWriter, pair TokenPair) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, pair)
}

// ClientIP uses a verified proxy address when TrustClientIP supplied one;
// otherwise it uses the immediate connection. Raw forwarding headers are ignored.
func ClientIP(r *http.Request) string {
	if address, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return address
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func tooManyAttempts(w http.ResponseWriter, retry time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
	httpx.Error(w, http.StatusTooManyRequests, "too many login attempts; try again later")
}

// Logout revokes the refresh token in the body, or every refresh token of
// the user when there is none. The gateway also refuses the access token
// until it expires.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u, ok := UserFromContext(ctx)
	if !ok {
		httpx.NotLoggedIn(w)
		return
	}
	var in refreshRequest
	// The body is optional.
	if err := httpx.DecodeJSON(w, r, &in); err != nil && !errors.Is(err, io.EOF) {
		httpx.BadRequest(w, "invalid JSON body")
		return
	}
	if err := h.tokens.Revoke(ctx, u.ID, in.RefreshToken); err != nil {
		slog.ErrorContext(ctx, "revoke refresh tokens", "error", err)
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.NotLoggedIn(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, u)
}

// ListStudents lets staff look up students by the optional q query parameter.
func (h *Handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.Students(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		slog.ErrorContext(r.Context(), "list students", "error", err)
		httpx.InternalError(w)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, users)
}
