package gateway

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestGatewayResolvesSessionAndSignsForTheRouteOwner(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keys := []ed25519.PublicKey{public}
	identity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claim, err := authn.Verify(keys, r.Header.Get(authn.IdentityHeader), routing.Identity)
		if err != nil || claim.Role != "gateway" || r.URL.Path != "/internal/sessions/resolve" {
			t.Error("unexpected identity request")
		}
		cookie, _ := r.Cookie("session")
		if cookie == nil || cookie.Value != "valid" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `{"user_id":42,"role":"STUDENT","expires_at":%q}`, time.Now().Add(time.Hour).Format(time.RFC3339))
	}))
	defer identity.Close()
	backend := func(service string) string {
		upstream := httptest.NewServer(auth.RequireServiceIdentity(keys, service)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, _ := auth.UserFromContext(r.Context())
			if u.ID != 42 || u.Role != auth.RoleStudent || r.Header.Get("Cookie") != "" {
				t.Error("gateway forwarded the wrong identity or session")
			}
			w.Header().Set("X-Test-Service", service)
			w.WriteHeader(http.StatusNoContent)
		})))
		t.Cleanup(upstream.Close)
		return upstream.URL
	}
	academic := backend(routing.Academic)
	gateway, err := New(private, map[string]string{
		routing.Identity: identity.URL, routing.Academic: academic, routing.Registration: academic,
		routing.Affairs: academic, routing.Notification: academic, routing.Grades: backend(routing.Grades),
	}, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method string
		path   string
		cookie string
		code   int
		owner  string
	}{
		{http.MethodGet, "/api/grades/me/results", "valid", http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/grades/sections/9/grades", "valid", http.StatusNoContent, routing.Grades},
		{http.MethodPut, "/api/grades/sections/9/grades", "valid", http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/grades/sections/9/grade-history", "valid", http.StatusNoContent, routing.Grades},
		{http.MethodGet, "/api/academic/terms", "valid", http.StatusNoContent, routing.Academic},
		{http.MethodGet, "/api/academic/lecturer/sections", "valid", http.StatusNoContent, routing.Academic},
		{http.MethodGet, "/api/grades/me/results", "expired", http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/grades/me/results", "", http.StatusUnauthorized, ""},
		{http.MethodGet, "/api/registration/sections", "", http.StatusUnauthorized, ""},
		{http.MethodGet, "/internal/sessions/resolve", "valid", http.StatusNotFound, ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set(authn.IdentityHeader, authn.Sign(private, authn.Identity{UserID: 9, Role: "AFFAIRS_STAFF"}, routing.Academic))
		if tc.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "session", Value: tc.cookie})
		}
		w := httptest.NewRecorder()
		gateway.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Errorf("%s %s with %q: status = %d, want %d", tc.method, tc.path, tc.cookie, w.Code, tc.code)
		}
		if owner := w.Header().Get("X-Test-Service"); owner != tc.owner {
			t.Errorf("%s %s with %q: owner = %q, want %q", tc.method, tc.path, tc.cookie, owner, tc.owner)
		}
	}
}

func TestRejectsUpstreamURLsWithCredentials(t *testing.T) {
	raw := (&url.URL{Scheme: "http", Host: "localhost", User: url.UserPassword("user", "secret")}).String()
	if _, err := parseOrigin(raw); err == nil {
		t.Fatal("upstream credentials accepted")
	}
}

func TestGatewayCORS(t *testing.T) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	identity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer identity.Close()

	gw, err := New(private, map[string]string{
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
