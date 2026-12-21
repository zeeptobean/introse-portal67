package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/server"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

type Gateway struct {
	verifier *authn.Verifier
	client   *http.Client
	cache    *redis.Client
	prefix   string
}

// New routes requests to the services. Every route except login and refresh
// needs an access token that verifier accepts.
func New(verifier *authn.Verifier, endpoints map[string]string, trusted []netip.Prefix, cache *redis.Client, prefix string) (http.Handler, error) {
	if prefix == "" {
		prefix = "p67"
	}
	g := &Gateway{verifier: verifier, cache: cache, prefix: prefix, client: &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	mux := http.NewServeMux()
	upstreams := map[string]*url.URL{}
	for service, routes := range routing.Routes {
		upstream := endpoints[service]
		target, err := parseOrigin(upstream)
		if err != nil {
			return nil, fmt.Errorf("%s upstream: %w", service, err)
		}
		upstreams[upstream] = target
		proxy := g.proxy(target)
		protected := g.authenticate(proxy)
		for _, route := range routes {
			if routing.Public[route] {
				mux.Handle(route, proxy)
			} else {
				mux.Handle(route, protected)
			}
		}
	}
	server.HealthRoutes(mux, func(ctx context.Context) error {
		for _, upstream := range upstreams {
			resp, err := g.request(ctx, upstream, "/api/ready")
			if err != nil {
				return err
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return errors.New("upstream unavailable")
			}
		}
		if cache != nil {
			return cache.Ping(ctx).Err()
		}
		return nil
	})
	allowedOrigins := parseAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	return auth.TrustClientIP(trusted, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Get("X-Request-ID")) == 0 || len(r.Header.Get("X-Request-ID")) > 128 {
			r.Header.Set("X-Request-ID", uuid.NewString())
		}
		w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		if handleCORS(w, r, allowedOrigins) {
			return
		}
		mux.ServeHTTP(w, r)
	})), nil
}

func parseAllowedOrigins(raw string) map[string]struct{} {
	defaults := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:4173",
		"http://127.0.0.1:4173",
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	}
	origins := make(map[string]struct{}, len(defaults))
	if strings.TrimSpace(raw) == "" {
		for _, o := range defaults {
			origins[o] = struct{}{}
		}
		return origins
	}
	for _, part := range strings.Split(raw, ",") {
		if o := strings.TrimSpace(part); o != "" {
			origins[o] = struct{}{}
		}
	}
	return origins
}

func handleCORS(w http.ResponseWriter, r *http.Request, allowed map[string]struct{}) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	w.Header().Add("Vary", "Origin")
	if _, ok := allowed[origin]; !ok {
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, Idempotency-Key")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func parseOrigin(raw string) (*url.URL, error) {
	target, err := url.Parse(raw)
	if err != nil || target.Host == "" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") ||
		(target.Path != "" && target.Path != "/") || target.RawQuery != "" || target.Fragment != "" {
		return nil, errors.New("expected an HTTP(S) origin")
	}
	return target, nil
}

func (g *Gateway) proxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.Header.Set("X-Forwarded-For", auth.ClientIP(request.In))
		},
		ModifyResponse: func(response *http.Response) error {
			r := response.Request
			claims, ok := r.Context().Value(claimsKey{}).(authn.Claims)
			if ok && g.cache != nil && r.URL.Path == "/api/auth/logout" && response.StatusCode == http.StatusOK {
				// The access token stays valid until it expires, so the
				// gateway refuses it from now on.
				ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
				defer cancel()
				if err := g.cache.Set(ctx, g.revokedKey(claims.ID), "1", time.Until(claims.ExpiresAt.Time)+time.Second).Err(); err != nil {
					return fmt.Errorf("deny logged-out access token: %w", err)
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			httpx.Error(w, http.StatusBadGateway, "backend unavailable")
		},
	}
}

type claimsKey struct{}

// authenticate verifies the access token locally (ADR-003) and refuses tokens
// of logged-out sessions or issued before the latest change to the account.
// Services verify the token again; the Cookie header never reaches them.
func (g *Gateway) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := g.verifier.Verify(authn.BearerToken(r.Header.Get("Authorization")))
		if err != nil {
			httpx.NotLoggedIn(w)
			return
		}
		if g.cache != nil {
			current, err := g.tokenCurrent(r.Context(), claims)
			if err != nil {
				httpx.Error(w, http.StatusServiceUnavailable, "token revocation check unavailable")
				return
			}
			if !current {
				httpx.NotLoggedIn(w)
				return
			}
		}
		r.Header.Del("Cookie")
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
	})
}

func (g *Gateway) tokenCurrent(ctx context.Context, claims authn.Claims) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	revoked, err := g.cache.Exists(ctx, g.revokedKey(claims.ID)).Result()
	if err != nil {
		return false, err
	}
	if revoked > 0 {
		return false, nil
	}
	return g.versionCurrent(ctx, claims.UserID(), claims.Version)
}

func (g *Gateway) request(ctx context.Context, base *url.URL, path string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, base.JoinPath(path).String(), nil)
	if err != nil {
		return nil, err
	}
	return g.client.Do(r)
}

func (g *Gateway) revokedKey(jti string) string {
	return fmt.Sprintf("%s:jwt-revoked:%s", g.prefix, jti)
}
