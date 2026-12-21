package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

// RequireAccessToken authenticates a request by its Bearer access token
// alone (ADR-003): the user comes from the token's claims, without a call to
// identity. The gateway has already refused tokens of logged-out sessions and
// changed accounts.
func RequireAccessToken(verifier *authn.Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := verifier.Verify(authn.BearerToken(r.Header.Get("Authorization")))
			role := Role(claims.Role)
			if err != nil || !role.Valid() {
				httpx.NotLoggedIn(w)
				return
			}
			user := User{tokenVersion: claims.Version, ID: claims.UserID(), Role: role, IsActive: true}
			if role == RoleStudent {
				user.InstitutionalID = claims.StudentID
			} else {
				user.InstitutionalID = claims.StaffID
			}
			next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
		})
	}
}

// RequireLogin verifies the Bearer access token, loads the user, and stores
// them in the request context. It responds 401 unless the user is active
// and the token is as new as the account's latest change.
func (h *Handler) RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		claims, err := h.verifier.Verify(authn.BearerToken(r.Header.Get("Authorization")))
		if err != nil {
			httpx.NotLoggedIn(w)
			return
		}
		u, err := h.service.store.versionedUser(ctx, claims.UserID())
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.NotLoggedIn(w)
			return
		}
		if err != nil {
			slog.ErrorContext(ctx, "load token user", "error", err)
			httpx.InternalError(w)
			return
		}
		if !u.IsActive || claims.Version < u.Version {
			httpx.NotLoggedIn(w)
			return
		}
		u.User.tokenVersion = claims.Version
		next.ServeHTTP(w, r.WithContext(withUser(ctx, u.User)))
	})
}

// RequireRole responds 403 unless the user has one of the given roles. It
// must run after RequireLogin or RequireAccessToken.
func RequireRole(roles ...Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok {
				httpx.NotLoggedIn(w)
				return
			}
			if !slices.Contains(roles, u.Role) {
				httpx.PermissionDenied(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
