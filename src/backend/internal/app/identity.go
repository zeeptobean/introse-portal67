package app

import (
	"context"
	"crypto/rsa"
	"net/http"
	"net/netip"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/server"
)

// NewIdentityHandler serves login and the account endpoints. It signs access
// tokens with signer and also accepts tokens of the older keys.
func NewIdentityHandler(pool *pgxpool.Pool, trusted []netip.Prefix, signer *authn.Signer, olderKeys []*rsa.PublicKey, limit auth.SharedLoginLimiter, checks ...func(context.Context) error) (http.Handler, error) {
	handler, err := auth.NewHandler(auth.NewService(auth.NewStore(pool)), signer, olderKeys...)
	if err != nil {
		return nil, err
	}
	handler.SharedLoginLimiter = limit
	handler.Managed = true
	mux := http.NewServeMux()
	server.HealthRoutes(mux, append([]func(context.Context) error{pool.Ping}, checks...)...)
	routes := serviceRoutes{mux, auth.Enforce(pool, "identity", handler.RequireLogin)}
	routes.mountIdentity(handler)
	routes.protected("GET /api/admin/accounts", handler.AdminRead, auth.RoleSystemAdmin)
	routes.protected("POST /api/admin/accounts", handler.CreateAccount, auth.RoleSystemAdmin)
	routes.protected("PUT /api/admin/accounts/{id}", handler.ManageAccount, auth.RoleSystemAdmin)
	routes.protected("PUT /api/admin/accounts/{id}/password", handler.ManageAccount, auth.RoleSystemAdmin)
	routes.protected("DELETE /api/admin/accounts/{id}/sessions", handler.ManageAccount, auth.RoleSystemAdmin)
	routes.protected("GET /api/admin/audit", handler.AdminRead, auth.RoleSystemAdmin)
	routes.protected("GET /api/admin/policies", handler.AdminRead, auth.RoleSystemAdmin)
	routes.protected("PUT /api/admin/policies", handler.Policy, auth.RoleSystemAdmin)
	routes.protected("GET /api/admin/security", handler.AdminRead, auth.RoleSystemAdmin)
	routes.protected("PUT /api/admin/security", handler.Security, auth.RoleSystemAdmin)
	return auth.TrustClientIP(trusted, requestTrace(mux)), nil
}
