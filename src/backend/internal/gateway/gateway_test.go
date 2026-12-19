package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/redisx"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestGatewayVerifiesAccessTokensForTheRouteOwner(t *testing.T) {
	signer, verifier := authntest.Keys(t)
	other, _ := authntest.Keys(t)
	expired := *signer
	expired.Now = func() time.Time { return time.Now().Add(-authn.AccessTTL - time.Second) }
	identity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test-Service", routing.Identity)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer identity.Close()
	backend := func(service string) string {
		upstream := httptest.NewServer(auth.RequireAccessToken(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, _ := auth.UserFromContext(r.Context())
			if u.ID != 42 || u.Role != auth.RoleStudent || r.Header.Get("Cookie") != "" {
				t.Error("gateway forwarded the wrong identity or a cookie")
			}
			w.Header().Set("X-Test-Service", service)
			w.WriteHeader(http.StatusNoContent)
		})))
		t.Cleanup(upstream.Close)
		return upstream.URL
	}
	academic := backend(routing.Academic)
	gateway, err := New(verifier, map[string]string{
		routing.Identity: identity.URL, routing.Academic: academic, routing.Registration: academic,
		routing.Affairs: academic, routing.Notification: academic, routing.Grades: backend(routing.Grades),
	}, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	valid := authntest.Bearer(t, signer, 42, "STUDENT")
	for _, tc := range []struct {
		method string
		path   string
		token  string
		code   int
		owner  string
	}{
		{http.MethodGet, "/api/grades/me/results", valid, http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/grades/sections/9/grades", valid, http.StatusNoContent, routing.Grades},
		{http.MethodPut, "/api/grades/sections/9/grades", valid, http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/grades/sections/9/grade-history", valid, http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/academic/terms", valid, http.StatusNoContent, routing.Academic},
		{http.MethodGet, "/api/academic/lecturer/sections", valid, http.StatusNoContent, routing.Academic},
		{http.MethodGet, "/api/auth/me", valid, http.StatusNoContent, routing.Identity},
		{http.MethodPost, "/api/auth/login", "", http.StatusNoContent, routing.Identity},
		{http.MethodPost, "/api/auth/refresh", "", http.StatusNoContent, routing.Identity},
		{http.MethodGet, "/api/auth/me", "", http.StatusUnauthorized, ""},
		{http.MethodPost, "/api/auth/logout", "", http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/grades/me/results", authntest.Bearer(t, &expired, 42, "STUDENT"), http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/grades/me/results", authntest.Bearer(t, other, 42, "STUDENT"), http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/grades/me/results", strings.TrimPrefix(valid, "Bearer "), http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/grades/me/results", "", http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/registration/sections", "", http.StatusUnauthorized, ""},
		{http.MethodGet, "/internal/sessions/resolve", valid, http.StatusNotFound, ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.AddCookie(&http.Cookie{Name: "portal67-access", Value: "x"})
		if tc.token != "" {
			r.Header.Set("Authorization", tc.token)
		}
		w := httptest.NewRecorder()
		gateway.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Errorf("%s %s: status = %d, want %d", tc.method, tc.path, w.Code, tc.code)
		}
		if owner := w.Header().Get("X-Test-Service"); owner != tc.owner {
			t.Errorf("%s %s: owner = %q, want %q", tc.method, tc.path, owner, tc.owner)
		}
	}
}

// TestGatewayRevokesTokens checks the Redis deny-list of logged-out access
// tokens and the refusal of tokens older than a change to the account.
func TestGatewayRevokesTokens(t *testing.T) {
	redisURL := os.Getenv("PORTAL67_TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("set PORTAL67_TEST_REDIS_URL to test token revocation")
	}
	cache, err := redisx.Open(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()
	prefix := "p67-test-" + uuid.NewString()
	t.Cleanup(func() {
		ctx := context.Background()
		keys, _ := cache.Keys(ctx, prefix+":*").Result()
		if len(keys) > 0 {
			cache.Del(ctx, keys...)
		}
	})
	signer, verifier := authntest.Keys(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	endpoints := map[string]string{}
	for service := range routing.Routes {
		endpoints[service] = upstream.URL
	}
	gateway, err := New(verifier, endpoints, nil, cache, prefix)
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, token string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		gateway.ServeHTTP(w, r)
		return w.Code
	}
	sign := func(userID, version int64) string {
		token, _, err := signer.Sign(authn.Claims{RegisteredClaims: jwtSubject(userID), Role: "STUDENT", Version: version})
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}

	loggedOut, kept := sign(1, 1), sign(1, 1)
	if code := call(http.MethodGet, "/api/grades/me/results", loggedOut); code != http.StatusOK {
		t.Fatalf("before logout status = %d, want 200", code)
	}
	if code := call(http.MethodPost, "/api/auth/logout", loggedOut); code != http.StatusOK {
		t.Fatalf("logout status = %d, want 200", code)
	}
	if code := call(http.MethodGet, "/api/grades/me/results", loggedOut); code != http.StatusUnauthorized {
		t.Fatalf("after logout status = %d, want 401", code)
	}
	if code := call(http.MethodGet, "/api/grades/me/results", kept); code != http.StatusOK {
		t.Fatalf("another token after logout status = %d, want 200", code)
	}

	// A directory event at version 3 refuses tokens issued before it.
	older, current := sign(2, 2), sign(2, 3)
	event := events.Event{Type: "identity.user.upserted", SchemaVersion: 1}
	event.Aggregate.ID, event.Aggregate.Version = "2", 3
	if err := InvalidateCachedUsers(cache, prefix)(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if code := call(http.MethodGet, "/api/grades/me/results", older); code != http.StatusUnauthorized {
		t.Fatalf("token older than the account status = %d, want 401", code)
	}
	if code := call(http.MethodGet, "/api/grades/me/results", current); code != http.StatusOK {
		t.Fatalf("current token status = %d, want 200", code)
	}
}

func TestRejectsUpstreamURLsWithCredentials(t *testing.T) {
	raw := (&url.URL{Scheme: "http", Host: "localhost", User: url.UserPassword("user", "secret")}).String()
	if _, err := parseOrigin(raw); err == nil {
		t.Fatal("upstream credentials accepted")
	}
}

func TestGatewayCORS(t *testing.T) {
	_, verifier := authntest.Keys(t)
	identity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer identity.Close()

	gw, err := New(verifier, map[string]string{
		routing.Identity: identity.URL, routing.Academic: identity.URL, routing.Registration: identity.URL,
		routing.Affairs: identity.URL, routing.Notification: identity.URL, routing.Grades: identity.URL,
	}, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	// Allowed origin preflight OPTIONS
	req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	w := httptest.NewRecorder()
	gw.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want %d", w.Code, http.StatusNoContent)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin = %q, want %q", got, "http://localhost:5173")
	}
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Allow-Credentials = %q, want true", got)
	}

	drop := httptest.NewRequest(http.MethodOptions, "/api/registration/sections/9", nil)
	drop.Header.Set("Origin", "http://localhost:5173")
	drop.Header.Set("Access-Control-Request-Method", "DELETE")
	drop.Header.Set("Access-Control-Request-Headers", "authorization,idempotency-key")
	preflight := httptest.NewRecorder()
	gw.ServeHTTP(preflight, drop)
	if preflight.Code != http.StatusNoContent || !strings.Contains(preflight.Header().Get("Access-Control-Allow-Headers"), "Idempotency-Key") {
		t.Fatalf("drop preflight: %d %v", preflight.Code, preflight.Header())
	}

	// Allowed origin actual POST
	postReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	postReq.Header.Set("Origin", "http://localhost:5173")
	postW := httptest.NewRecorder()
	gw.ServeHTTP(postW, postReq)
	if got := postW.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("POST Allow-Origin = %q, want %q", got, "http://localhost:5173")
	}

	// Disallowed origin must not receive Allow-Origin
	badReq := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
	badReq.Header.Set("Origin", "https://evil.example")
	badW := httptest.NewRecorder()
	gw.ServeHTTP(badW, badReq)
	if got := badW.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("disallowed origin got Allow-Origin = %q", got)
	}
}

func jwtSubject(userID int64) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{Subject: strconv.FormatInt(userID, 10)}
}
