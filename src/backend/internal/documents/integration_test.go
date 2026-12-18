package documents

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

func TestDocumentsServiceAndHandlerLifecycle(t *testing.T) {
	ctx, pool := documentsTestDB(t)
	var student1ID, student2ID, staffID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
		VALUES ('doc-student1@example.test', 'unused', '24129001', 'Doc Student One', '2006-01-01', 'STUDENT')
		RETURNING id`).Scan(&student1ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
		VALUES ('doc-student2@example.test', 'unused', '24129002', 'Doc Student Two', '2006-01-02', 'STUDENT')
		RETURNING id`).Scan(&student2ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
		VALUES ('doc-staff1@example.test', 'unused', 'NV9001', 'Doc Staff One', '1990-01-01', 'AFFAIRS_STAFF')
		RETURNING id`).Scan(&staffID); err != nil {
		t.Fatal(err)
	}

	student1 := auth.User{ID: student1ID, Role: auth.RoleStudent}
	student2 := auth.User{ID: student2ID, Role: auth.RoleStudent}
	staff := auth.User{ID: staffID, Role: auth.RoleAffairsStaff}

	svc := NewService(NewStore(pool))
	created, err := svc.Submit(ctx, student1, SubmitInput{
		RequestType: TypeTranscript,
		Purpose:     "  Scholarship application  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != StatusPending || created.Purpose != "Scholarship application" || len(created.History) != 1 {
		t.Fatalf("unexpected created request: %+v", created)
	}

	ownList, err := svc.List(ctx, student1, nil)
	if err != nil || len(ownList) != 1 {
		t.Fatalf("student1 list = %+v, err = %v", ownList, err)
	}
	otherList, err := svc.List(ctx, student2, nil)
	if err != nil || len(otherList) != 0 {
		t.Fatalf("student2 list = %+v, err = %v", otherList, err)
	}
	pending := StatusPending
	staffList, err := svc.List(ctx, staff, &pending)
	if err != nil || len(staffList) != 1 {
		t.Fatalf("staff list = %+v, err = %v", staffList, err)
	}

	if _, err := svc.Get(ctx, student2, created.ID); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("cross-student Get error = %v, want ErrRequestNotFound", err)
	}
	if got, err := svc.Get(ctx, student1, created.ID); err != nil || got.ID != created.ID {
		t.Fatalf("owner Get = %+v, err = %v", got, err)
	}
	if _, err := svc.Decide(ctx, staff, 999999, DecisionInput{Status: StatusApproved, Comment: "Missing"}); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("missing Decide error = %v, want ErrRequestNotFound", err)
	}

	decided, err := svc.Decide(ctx, staff, created.ID, DecisionInput{
		Status:  StatusApproved,
		Comment: "  Ready for pickup  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if decided.Status != StatusApproved || decided.DecidedAt == nil || decided.DecisionComment == nil ||
		*decided.DecisionComment != "Ready for pickup" || len(decided.History) != 2 {
		t.Fatalf("unexpected decided request: %+v", decided)
	}
	if _, err := svc.Decide(ctx, staff, created.ID, DecisionInput{Status: StatusRejected, Comment: "Duplicate"}); !errors.Is(err, ErrAlreadyDecided) {
		t.Fatalf("re-decide error = %v, want ErrAlreadyDecided", err)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(svc)
	serveAs := func(role auth.Role, uid int64, fn http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
		r.Header.Set(authn.IdentityHeader, authn.Sign(priv, authn.Identity{UserID: uid, Role: string(role)}, "affairs"))
		w := httptest.NewRecorder()
		auth.RequireServiceIdentity([]ed25519.PublicKey{pub}, "affairs")(fn).ServeHTTP(w, r)
		return w
	}

	r := httptest.NewRequest(http.MethodPost, "/api/affairs/document-requests", bytes.NewBufferString(`{"request_type":"other","purpose":"Visa support"}`))
	w := serveAs(auth.RoleStudent, student2ID, h.Submit, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("Handler.Submit status = %d, want 201", w.Code)
	}
	var submitted Request
	if err := json.Unmarshal(w.Body.Bytes(), &submitted); err != nil {
		t.Fatal(err)
	}

	r = httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests", nil)
	if w := serveAs(auth.RoleStudent, student2ID, h.List, r); w.Code != http.StatusOK {
		t.Fatalf("Handler.List status = %d, want 200", w.Code)
	}

	idStr := strconv.FormatInt(submitted.ID, 10)
	r = httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests/"+idStr, nil)
	r.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleAffairsStaff, staffID, h.Get, r); w.Code != http.StatusOK {
		t.Fatalf("Handler.Get status = %d, want 200", w.Code)
	}

	r = httptest.NewRequest(http.MethodPatch, "/api/affairs/document-requests/"+idStr, bytes.NewBufferString(`{"status":"rejected","comment":"Need letter"}`))
	r.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleAffairsStaff, staffID, h.Decide, r); w.Code != http.StatusOK {
		t.Fatalf("Handler.Decide status = %d, want 200", w.Code)
	}
}

func documentsTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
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
	schema := "portal67_doc_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
