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
	mux := http.NewServeMux()
	server.HealthRoutes(mux, append([]func(context.Context) error{pool.Ping}, checks...)...)
	serviceRoutes{mux, handler.RequireLogin}.mountIdentity(handler)
	return auth.TrustClientIP(trusted, requestTrace(mux)), nil
}
