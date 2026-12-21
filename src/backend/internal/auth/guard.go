package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

type auditWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// Only pass server-selected metadata. Never log bodies, headers or credentials.
func audit(ctx context.Context, db auditWriter, r *http.Request, actor int64, action, target string, status int, details any) error {
	data, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO portal67_security.audit(actor_id,client_ip,action,target,status,details)
 VALUES(nullif($1::bigint,0),$2,$3,$4,$5,$6)`, actor, ClientIP(r), action, target, status, data)
	return err
}

func record(ctx context.Context, db auditWriter, r *http.Request, actor int64, action string, status int) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := audit(ctx, db, r, actor, action, r.Pattern, status, nil); err != nil {
		slog.Error("security log write failed", "actor", actor, "route", r.Pattern, "ip", ClientIP(r), "action", action, "status", status, "error", err)
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

// Apply additional restrictions before the fixed role and ownership checks.
// Resolve permissions by service owner so all aliases obey the same rule.
func Enforce(pool *pgxpool.Pool, service string, login func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return login(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, _ := UserFromContext(r.Context())
			result := &statusWriter{w, http.StatusOK}
			defer func() {
				if result.status == http.StatusForbidden {
					record(r.Context(), pool, r, user.ID, "access.denied", result.status)
				}
			}()
			operation := "write"
			if r.Method == "GET" || r.Method == "HEAD" {
				operation = "read"
			}
			// Identity's session controls are always available to the account holder.
			if service != "identity" || r.Pattern == "GET /api/auth/staff/students" {
				var revoked, restricted bool
				err := pool.QueryRow(r.Context(), `SELECT
    EXISTS(SELECT FROM portal67_security.revocations WHERE user_id=$1 AND min_version>$2),
    EXISTS(SELECT FROM portal67_security.restrictions WHERE role=$3 AND service=$4 AND operation=$5)`,
					user.ID, user.tokenVersion, user.Role, service, operation).Scan(&revoked, &restricted)
				if err != nil {
					httpx.Error(result, 503, "authorization unavailable")
					return
				}
				if revoked {
					httpx.NotLoggedIn(result)
					return
				}
				if restricted {
					httpx.PermissionDenied(result)
					return
				}
			}
			next.ServeHTTP(result, r)
		}))
	}
}
