package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
)

func TestNormalizeIdentifier(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"gv0001", "GV0001"},
		{"  \t nv0001 \n ", "NV0001"},
		{" 24120001 ", "24120001"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := NormalizeIdentifier(tc.in); got != tc.want {
			t.Errorf("NormalizeIdentifier(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNewServiceAndHasher(t *testing.T) {
	svc := NewService(nil)
	if svc == nil || svc.hasher == nil || svc.dummyHash == "" {
		t.Fatal("NewService(nil) did not initialize hasher and dummyHash")
	}
	if needsRehash(svc.dummyHash) {
		t.Fatal("dummyHash unexpectedly requires rehash")
	}

	ok, err := svc.hasher.compare(t.Context(), "portal67-dummy-password", svc.dummyHash)
	if err != nil || !ok {
		t.Fatalf("compare(correct) = (%v, %v), want (true, nil)", ok, err)
	}
	ok, err = svc.hasher.compare(t.Context(), "wrong-password", svc.dummyHash)
	if err != nil || ok {
		t.Fatalf("compare(wrong) = (%v, %v), want (false, nil)", ok, err)
	}

	// Fill all hashing slots first so acquire deterministically waits on ctx.Done().
	for range maxConcurrentHashes {
		if err := svc.hasher.acquire(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for range maxConcurrentHashes {
			svc.hasher.release()
		}
	}()
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := svc.hasher.compare(canceled, "x", svc.dummyHash); err == nil {
		t.Fatal("compare(canceled ctx) = nil, want context cancellation error")
	}
	if _, err := svc.hasher.create(canceled, "x"); err == nil {
		t.Fatal("create(canceled ctx) = nil, want context cancellation error")
	}
}

func TestUserContextAndMiddleware(t *testing.T) {
	if _, ok := UserFromContext(t.Context()); ok {
		t.Fatal("UserFromContext(empty) = true, want false")
	}

	u := User{ID: 7, Email: "u@portal67.test", FullName: "Test User", Role: RoleStudent, IsActive: true}
	got, ok := UserFromContext(withUser(t.Context(), u))
	if !ok || got.ID != u.ID || got.Role != u.Role {
		t.Fatalf("UserFromContext() = (%+v, %v), want (%+v, true)", got, ok, u)
	}

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	roleMW := RequireRole(RoleAffairsStaff)(okHandler)

	w := httptest.NewRecorder()
	roleMW.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("RequireRole(no user) status = %d, want 401", w.Code)
	}

	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(withUser(req.Context(), u))
	roleMW.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("RequireRole(wrong role) status = %d, want 403", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(withUser(req.Context(), User{ID: 5, Role: RoleAffairsStaff}))
	roleMW.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("RequireRole(allowed role) status = %d, want 200", w.Code)
	}

	signer, verifier := authntest.Keys(t)
	other, _ := authntest.Keys(t)
	expired := *signer
	expired.Now = func() time.Time { return time.Now().Add(-authn.AccessTTL - time.Second) }
	sign := func(s *authn.Signer, subject, role string) string {
		token, _, err := s.Sign(authn.Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: subject}, Role: role, StaffID: "GV0001"})
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}
	svcMW := RequireAccessToken(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cu, ok := UserFromContext(r.Context())
		if !ok || cu.ID != 11 || cu.Role != RoleLecturer || !cu.IsActive || cu.InstitutionalID != "GV0001" {
			t.Errorf("unexpected context user: %+v ok=%v", cu, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	for _, tc := range []struct {
		name  string
		token string
		want  int
	}{
		{"missing header", "", http.StatusUnauthorized},
		{"other key", sign(other, "11", string(RoleLecturer)), http.StatusUnauthorized},
		{"expired", sign(&expired, "11", string(RoleLecturer)), http.StatusUnauthorized},
		{"not bearer", strings.TrimPrefix(sign(signer, "11", string(RoleLecturer)), "Bearer "), http.StatusUnauthorized},
		{"non-positive user id", sign(signer, "0", string(RoleLecturer)), http.StatusUnauthorized},
		{"invalid role", sign(signer, "11", "staff"), http.StatusUnauthorized},
		{"valid token", sign(signer, "11", string(RoleLecturer)), http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.token != "" {
				r.Header.Set("Authorization", tc.token)
			}
			svcMW.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("%s status = %d, want %d", tc.name, w.Code, tc.want)
			}
		})
	}
}

func TestHandlerValidationAndRateLimits(t *testing.T) {
	h := testHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	r.RemoteAddr = "198.51.100.1:4321"
	if got := ClientIP(r); got != "198.51.100.1" {
		t.Errorf("ClientIP(host:port) = %q, want %q", got, "198.51.100.1")
	}
	r.RemoteAddr = "198.51.100.1"
	if got := ClientIP(r); got != "198.51.100.1" {
		t.Errorf("ClientIP(bare) = %q, want %q", got, "198.51.100.1")
	}

	w := httptest.NewRecorder()
	h.Me(w, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Me(no user) status = %d, want 401", w.Code)
	}

	w = httptest.NewRecorder()
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq = meReq.WithContext(withUser(meReq.Context(), User{ID: 42, Email: "me@portal67.test", Role: RoleStudent}))
	h.Me(w, meReq)
	if w.Code != http.StatusOK {
		t.Fatalf("Me(user) status = %d, want 200", w.Code)
	}
	var decoded User
	if err := json.Unmarshal(w.Body.Bytes(), &decoded); err != nil || decoded.ID != 42 {
		t.Fatalf("Me body = %s, err = %v", w.Body.String(), err)
	}

	w = httptest.NewRecorder()
	tooManyAttempts(w, 2500*time.Millisecond)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") != strconv.Itoa(3) {
		t.Fatalf("tooManyAttempts = (%d, Retry-After=%q), want (429, 3)", w.Code, w.Header().Get("Retry-After"))
	}

	// Bad JSON and missing fields return 400.
	w = httptest.NewRecorder()
	badJSON := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString("{bad"))
	badJSON.RemoteAddr = "198.51.100.2:1111"
	h.Login(w, badJSON)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Login(bad JSON) status = %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	missingCreds := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"","password":""}`))
	missingCreds.RemoteAddr = "198.51.100.3:1111"
	h.Login(w, missingCreds)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Login(empty creds) status = %d, want 400", w.Code)
	}

	// Pre-exhaust identifier limiter so Login returns 429 before invoking service.Authenticate.
	for range loginAttemptsPerIdentifier {
		h.loginByIdentifier.allow("GV0001")
	}
	w = httptest.NewRecorder()
	limitedIdentifier := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":" gv0001 ","password":"secret"}`))
	limitedIdentifier.RemoteAddr = "198.51.100.4:1111"
	h.Login(w, limitedIdentifier)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("Login(identifier rate limit) status = %d, want 429", w.Code)
	}

	// Exhaust IP limiter on a fresh handler and confirm 429.
	ipHandler := testHandler(t)
	for range loginAttemptsPerIP {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString("{bad"))
		req.RemoteAddr = "203.0.113.9:1234"
		ipHandler.Login(httptest.NewRecorder(), req)
	}
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString("{bad"))
	req.RemoteAddr = "203.0.113.9:1234"
	ipHandler.Login(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("Login(IP rate limit) status = %d, want 429", w.Code)
	}
}

func TestRoleValid(t *testing.T) {
	for _, role := range []Role{RoleStudent, RoleLecturer, RoleAcademicStaff, RoleAffairsStaff, RoleSystemAdmin} {
		if !role.Valid() {
			t.Errorf("Role(%q).Valid() = false, want true", role)
		}
	}
	for _, role := range []Role{"", "student", "staff", "PRIMARY", "ADMIN"} {
		if role.Valid() {
			t.Errorf("Role(%q).Valid() = true, want false", role)
		}
	}
}

func testHandler(t *testing.T) *Handler {
	t.Helper()
	signer, _ := authntest.Keys(t)
	h, err := NewHandler(NewService(nil), signer)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
