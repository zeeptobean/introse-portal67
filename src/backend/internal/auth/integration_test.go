package auth

import (
	"bytes"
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
	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

	sessions := scs.New()
	h := NewHandler(svc, sessions)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.Handle("POST /api/auth/logout", h.RequireLogin(http.HandlerFunc(h.Logout)))
	mux.Handle("GET /api/auth/me", h.RequireLogin(http.HandlerFunc(h.Me)))
	mux.Handle("GET /api/auth/staff/students", h.RequireLogin(http.HandlerFunc(h.ListStudents)))
	serverHandler := sessions.LoadAndSave(mux)

	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"24127001","password":"portal67"}`))
	loginReq.RemoteAddr = "127.0.0.1:10000"
	loginRec := httptest.NewRecorder()
	serverHandler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("Handler.Login status = %d, want 200 (%s)", loginRec.Code, loginRec.Body.String())
	}
	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie after login")
	}

	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.AddCookie(cookies[0])
	meRec := httptest.NewRecorder()
	serverHandler.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("Handler.Me status = %d, want 200", meRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/auth/staff/students?q=Renamed", nil)
	listReq.AddCookie(cookies[0])
	listRec := httptest.NewRecorder()
	serverHandler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("Handler.ListStudents status = %d, want 200", listRec.Code)
	}
	var listed []User
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("ListStudents body = %s, err = %v", listRec.Body.String(), err)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.AddCookie(cookies[0])
	logoutRec := httptest.NewRecorder()
	serverHandler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("Handler.Logout status = %d, want 200", logoutRec.Code)
	}

	afterLogout := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	afterLogout.AddCookie(cookies[0])
	afterRec := httptest.NewRecorder()
	serverHandler.ServeHTTP(afterRec, afterLogout)
	if afterRec.Code != http.StatusUnauthorized {
		t.Fatalf("Handler.Me after logout status = %d, want 401", afterRec.Code)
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
