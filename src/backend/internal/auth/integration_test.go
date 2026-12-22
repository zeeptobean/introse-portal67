package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
)

func TestAuthServiceAndHandlerLifecycle(t *testing.T) {
	ctx, pool := authTestDB(t)

	currentHash, err := argon2id.CreateHash("portal67", hashParams)
	if err != nil {
		t.Fatal(err)
	}
	legacyHash, err := argon2id.CreateHash("portal67", &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	})
	if err != nil {
		t.Fatal(err)
	}

	var activeID, legacyID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, is_active, program_track, cohort_year)
		VALUES ('auth-active@example.test', $1, '24127001', 'Active Student', '2006-01-01', 'STUDENT', true, 'PROJECT_BASED', 2024)
		RETURNING id`, currentHash).Scan(&activeID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, is_active)
		VALUES ('auth-legacy@example.test', $1, '24127002', 'Legacy Student', '2006-01-02', 'STUDENT', true)
		RETURNING id`, legacyHash).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	profileStore := NewStore(pool)
	p, err := profileStore.profile(ctx, activeID)
	if err != nil || p.Version != 0 || !p.valid() {
		t.Fatalf("initial profile: %v", err)
	}
	p.Fields["phone"] = "0900000000"
	saved, err := profileStore.saveProfile(ctx, activeID, p)
	if err != nil || saved.Version != 1 {
		t.Fatalf("save profile: %v", err)
	}
	if _, err := profileStore.saveProfile(ctx, activeID, p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("stale profile edit: %v", err)
	}
	saved.Fields["phone"] = "0900000001"
	if _, err := profileStore.saveProfile(ctx, activeID, saved); err != nil {
		t.Fatal(err)
	}
	own, err := profileStore.profile(ctx, activeID)
	if err != nil || own.Version != 2 || own.Fields["phone"] != "0900000001" {
		t.Fatalf("profile read: %v", err)
	}
	otherProfile, err := profileStore.profile(ctx, legacyID)
	if err != nil || len(otherProfile.Fields) != 0 {
		t.Fatal("private fields leaked across accounts")
	}
	p.Fields["role"] = "SYSTEM_ADMIN"
	if p.valid() {
		t.Fatal("accepted a managed field")
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, is_active)
		VALUES ('auth-inactive@example.test', $1, '24127003', 'Inactive Student', '2006-01-03', 'STUDENT', false)`, currentHash); err != nil {
		t.Fatal(err)
	}

	svc := NewService(NewStore(pool))

	u, err := svc.Authenticate(ctx, " 24127001 ", "portal67")
	if err != nil || u.ID != activeID {
		t.Fatalf("Authenticate(active) = (%+v, %v), want id %d", u, err, activeID)
	}

	// Legacy hash authenticates and transparently upgrades to hashParams.
	lu, err := svc.Authenticate(ctx, "24127002", "portal67")
	if err != nil || lu.ID != legacyID {
		t.Fatalf("Authenticate(legacy) = (%+v, %v), want id %d", lu, err, legacyID)
	}
	var updatedHash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = $1", legacyID).Scan(&updatedHash); err != nil {
		t.Fatal(err)
	}
	if needsRehash(updatedHash) {
		t.Fatal("legacy password hash was not upgraded after successful login")
	}

	if _, err := svc.Authenticate(ctx, "24127001", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Authenticate(wrong pass) = %v, want ErrInvalidCredentials", err)
	}
	if _, err := svc.Authenticate(ctx, "24199999", "portal67"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Authenticate(unknown) = %v, want ErrInvalidCredentials", err)
	}
	if _, err := svc.Authenticate(ctx, "24127003", "portal67"); !errors.Is(err, ErrInactive) {
		t.Fatalf("Authenticate(inactive) = %v, want ErrInactive", err)
	}

	if got, err := svc.UserByID(ctx, activeID); err != nil || got.ID != activeID ||
		got.ProgramTrack == nil || *got.ProgramTrack != TrackProjectBased || got.CohortYear == nil || *got.CohortYear != 2024 {
		t.Fatalf("UserByID(active) = (%+v, %v)", got, err)
	}
	if _, err := svc.UserByID(ctx, 999999); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("UserByID(missing) = %v, want ErrUserNotFound", err)
	}

	students, err := svc.Students(ctx, "Legacy")
	if err != nil || len(students) != 1 || students[0].ID != legacyID {
		t.Fatalf("Students(Legacy) = (%+v, %v)", students, err)
	}

	if _, err := svc.store.updateUser(ctx, activeID, UserUpdate{}); err == nil {
		t.Fatal("updateUser(empty) = nil, want error")
	}
	newName := "Active Renamed"
	updatedUser, err := svc.store.updateUser(ctx, activeID, UserUpdate{FullName: &newName})
	if err != nil || updatedUser.FullName != newName {
		t.Fatalf("updateUser() = (%+v, %v)", updatedUser, err)
	}

	signer, _ := authntest.Keys(t)
	h, err := NewHandler(svc, signer)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("POST /api/auth/refresh", h.Refresh)
	mux.Handle("POST /api/auth/logout", h.RequireLogin(http.HandlerFunc(h.Logout)))
	mux.Handle("GET /api/auth/me", h.RequireLogin(http.HandlerFunc(h.Me)))
	mux.Handle("GET /api/auth/staff/students", h.RequireLogin(http.HandlerFunc(h.ListStudents)))
	call := func(method, path, access, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:10000"
		if access != "" {
			r.Header.Set("Authorization", "Bearer "+access)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	tokens := func(w *httptest.ResponseRecorder) TokenPair {
		t.Helper()
		var pair TokenPair
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &pair) != nil {
			t.Fatalf("token response = %d %s, want 200", w.Code, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("token response may be cached")
		}
		return pair
	}
	refresh := func(token string) *httptest.ResponseRecorder {
		return call(http.MethodPost, "/api/auth/refresh", "", `{"refresh_token":"`+token+`"}`)
	}

	login := tokens(call(http.MethodPost, "/api/auth/login", "", `{"identifier":"24127001","password":"portal67"}`))
	if login.TokenType != "Bearer" || login.ExpiresIn != 900 || login.User.ID != activeID ||
		login.RefreshExpiresIn < 7*24*3600-5 || login.RefreshExpiresIn > 7*24*3600 {
		t.Fatalf("login = %+v", login)
	}
	claims, err := h.verifier.Verify(login.AccessToken)
	if err != nil || claims.UserID() != activeID || claims.Role != "STUDENT" || claims.StudentID != "24127001" ||
		claims.StaffID != "" || claims.ProgramTrack != "PROJECT_BASED" || claims.Cohort != 2024 {
		t.Fatalf("access claims = %+v, %v", claims, err)
	}

	if w := call(http.MethodGet, "/api/auth/me", login.AccessToken, ""); w.Code != http.StatusOK {
		t.Fatalf("Me status = %d, want 200", w.Code)
	}
	if w := call(http.MethodGet, "/api/auth/me", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("Me without token status = %d, want 401", w.Code)
	}
	listRec := call(http.MethodGet, "/api/auth/staff/students?q=Renamed", login.AccessToken, "")
	var listed []User
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); listRec.Code != http.StatusOK || err != nil || len(listed) != 1 {
		t.Fatalf("ListStudents = %d %s, err = %v", listRec.Code, listRec.Body.String(), err)
	}

	// Refreshing rotates the refresh token and keeps the login's expiry.
	second := tokens(refresh(login.RefreshToken))
	if second.RefreshToken == login.RefreshToken || second.AccessToken == login.AccessToken ||
		second.RefreshExpiresIn > login.RefreshExpiresIn {
		t.Fatalf("refresh did not rotate: %+v", second)
	}
	// A parallel request may still present the old token for a moment.
	third := tokens(refresh(login.RefreshToken))
	// Presenting it after the grace period revokes the whole family.
	if _, err := pool.Exec(ctx, "UPDATE refresh_tokens SET rotated_at = now() - interval '1 minute' WHERE rotated_at IS NOT NULL"); err != nil {
		t.Fatal(err)
	}
	if w := refresh(login.RefreshToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("reused refresh token status = %d, want 401", w.Code)
	}
	for _, token := range []string{second.RefreshToken, third.RefreshToken} {
		if w := refresh(token); w.Code != http.StatusUnauthorized {
			t.Fatalf("refresh token of a revoked family status = %d, want 401", w.Code)
		}
	}
	for _, body := range []string{`{"refresh_token":"unknown"}`, `{"refresh_token":""}`, `{bad`} {
		if w := call(http.MethodPost, "/api/auth/refresh", "", body); w.Code != http.StatusUnauthorized && w.Code != http.StatusBadRequest {
			t.Fatalf("refresh(%s) status = %d", body, w.Code)
		}
	}

	// A refresh token stops working after seven days.
	old := tokens(call(http.MethodPost, "/api/auth/login", "", `{"identifier":"24127001","password":"portal67"}`))
	if _, err := pool.Exec(ctx, "UPDATE refresh_tokens SET expires_at = now() - interval '1 second' WHERE revoked_at IS NULL"); err != nil {
		t.Fatal(err)
	}
	if w := refresh(old.RefreshToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired refresh token status = %d, want 401", w.Code)
	}

	// An access token stops working after 15 minutes.
	session := tokens(call(http.MethodPost, "/api/auth/login", "", `{"identifier":"24127001","password":"portal67"}`))
	signer.Now = func() time.Time { return time.Now().Add(-901 * time.Second) }
	stale := tokens(refresh(session.RefreshToken))
	signer.Now = nil
	if w := call(http.MethodGet, "/api/auth/me", stale.AccessToken, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("Me with a 901 s old token status = %d, want 401", w.Code)
	}
	// Deactivated users lose access and cannot refresh.
	if _, err := pool.Exec(ctx, "UPDATE users SET is_active = false WHERE id = $1", activeID); err != nil {
		t.Fatal(err)
	}
	if w := call(http.MethodGet, "/api/auth/me", session.AccessToken, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("Me of an inactive user status = %d, want 401", w.Code)
	}
	if w := refresh(stale.RefreshToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("refresh of an inactive user status = %d, want 401", w.Code)
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET is_active = true WHERE id = $1", activeID); err != nil {
		t.Fatal(err)
	}

	// Logging out revokes the given login only, or every login without a body.
	first := tokens(call(http.MethodPost, "/api/auth/login", "", `{"identifier":"24127001","password":"portal67"}`))
	other := tokens(call(http.MethodPost, "/api/auth/login", "", `{"identifier":"24127001","password":"portal67"}`))
	if w := call(http.MethodPost, "/api/auth/logout", first.AccessToken, `{"refresh_token":"`+first.RefreshToken+`"}`); w.Code != http.StatusOK {
		t.Fatalf("Logout status = %d, want 200", w.Code)
	}
	if w := refresh(first.RefreshToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status = %d, want 401", w.Code)
	}
	other = tokens(refresh(other.RefreshToken))
	if w := call(http.MethodPost, "/api/auth/logout", other.AccessToken, ""); w.Code != http.StatusOK {
		t.Fatalf("Logout without body status = %d, want 200", w.Code)
	}
	if w := refresh(other.RefreshToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logging out everywhere status = %d, want 401", w.Code)
	}
}

func authTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("PORTAL67_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PORTAL67_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid integration test database configuration")
	}
	t.Cleanup(admin.Close)
	schema := "portal67_auth_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("drop integration schema: %v", err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid integration test database configuration")
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	migrations, err := filepath.Glob("../../db/migrations/*.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: %v", err)
	}
	for _, path := range migrations {
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(sql), "-- +goose Down")
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	return ctx, pool
}

func TestStudentSearchPrioritizesExactIdentifier(t *testing.T) {
	ctx, pool := authTestDB(t)
	_, err := pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role, is_active, program_track, cohort_year)
		SELECT 'demo' || i || '@example.test', 'unused', 'ID001' || i, 'A Student', DATE '2006-01-01', 'STUDENT', true, 'STANDARD', 2024
		FROM generate_series(1, 55) AS i
		UNION ALL
		SELECT 'last@example.test', 'unused', 'ID001', 'Z Student', DATE '2006-01-01', 'STUDENT', true, 'STANDARD', 2024`)
	if err != nil {
		t.Fatal(err)
	}
	students, err := NewStore(pool).listStudents(ctx, " id001 ")
	if err != nil {
		t.Fatal(err)
	}
	if len(students) != 50 || students[0].InstitutionalID != "ID001" {
		t.Fatal("exact institutional ID must be first even when more than 50 students match")
	}
}
