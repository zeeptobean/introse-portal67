package documents

import (
	"bytes"
	"context"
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
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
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
		RequestType: TypeOfficialTranscript,
		Purpose:     "  Scholarship application  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != StatusSubmitted || created.Version != 1 || created.Purpose != "Scholarship application" ||
		len(created.History) != 1 || len(created.Revisions) != 1 {
		t.Fatalf("unexpected created request: %+v", created)
	}

	if own, err := svc.Mine(ctx, student1); err != nil || len(own) != 1 {
		t.Fatalf("student1 requests = %+v, err = %v", own, err)
	}
	if other, err := svc.Mine(ctx, student2); err != nil || len(other) != 0 {
		t.Fatalf("student2 requests = %+v, err = %v", other, err)
	}
	if queue, err := svc.Queue(ctx, staff); err != nil || len(queue) != 1 {
		t.Fatalf("staff queue = %+v, err = %v", queue, err)
	}
	if _, err := svc.Get(ctx, student2, created.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("cross-student Get error = %v, want ErrForbidden", err)
	}
	if got, err := svc.Get(ctx, student1, created.ID); err != nil || got.ID != created.ID {
		t.Fatalf("owner Get = %+v, err = %v", got, err)
	}
	if _, err := svc.Review(ctx, staff, 999999, ReviewInput{Status: StatusUnderReview, Version: 1}); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("missing Review error = %v, want ErrRequestNotFound", err)
	}

	// SUBMITTED cannot be approved before someone reviews it.
	var conflict *ConflictError
	if _, err := svc.Review(ctx, staff, created.ID, ReviewInput{Status: StatusApproved, Version: 1, Reason: "ok"}); !errors.As(err, &conflict) {
		t.Fatalf("skip review error = %v, want *ConflictError", err)
	}
	review := func(in ReviewInput) Request {
		t.Helper()
		r, err := svc.Review(ctx, staff, created.ID, in)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := review(ReviewInput{Status: StatusUnderReview, Version: 1})
	if r.Status != StatusUnderReview || r.Version != 2 {
		t.Fatalf("after review: %+v", r)
	}

	// Staff ask for information; the student revises and the request returns
	// to SUBMITTED with both revisions kept (BR-16).
	r = review(ReviewInput{Status: StatusRequiresInformation, Version: 2, Reason: "Which scholarship is it for?"})
	if r.Status != StatusRequiresInformation || r.StaffReason == nil || *r.StaffReason != "Which scholarship is it for?" {
		t.Fatalf("after question: %+v", r)
	}
	if _, err := svc.Revise(ctx, student2, created.ID, ReviseInput{Purpose: "Not mine", Version: 3}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("cross-student Revise error = %v, want ErrForbidden", err)
	}
	if _, err := svc.Revise(ctx, student1, created.ID, ReviseInput{Purpose: "Stale", Version: 2}); !errors.As(err, &conflict) {
		t.Fatalf("stale Revise error = %v, want *ConflictError", err)
	}
	r, err = svc.Revise(ctx, student1, created.ID, ReviseInput{Purpose: " HCMUS merit scholarship ", Version: 3})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != StatusSubmitted || r.Version != 4 || r.Purpose != "HCMUS merit scholarship" || len(r.Revisions) != 2 ||
		r.Revisions[0].Purpose != "Scholarship application" || r.Revisions[1].Number != 2 {
		t.Fatalf("after revision: %+v", r)
	}
	if _, err := svc.Revise(ctx, student1, created.ID, ReviseInput{Purpose: "Again", Version: 4}); !errors.As(err, &conflict) {
		t.Fatalf("Revise outside REQUIRES_INFORMATION error = %v, want *ConflictError", err)
	}
	review(ReviewInput{Status: StatusUnderReview, Version: 4})

	// TC-34: two staff decide version 5 at once; exactly one wins.
	results := make(chan error, 2)
	for _, in := range []ReviewInput{
		{Status: StatusApproved, Version: 5, Reason: "  Verified and ready for pickup.  "},
		{Status: StatusRejected, Version: 5, Reason: "Duplicate"},
	} {
		go func() {
			_, err := svc.Review(ctx, staff, created.ID, in)
			results <- err
		}()
	}
	var wins, conflicts int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			wins++
		case errors.As(err, &conflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("concurrent review: %d succeeded and %d conflicted, want 1 and 1", wins, conflicts)
	}
	decided, err := svc.Get(ctx, student1, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if decided.Version != 6 || len(decided.History) != 6 || decided.StaffReason == nil {
		t.Fatalf("unexpected decided request: %+v", decided)
	}
	if decided.Status == StatusApproved {
		if r := review(ReviewInput{Status: StatusCompleted, Version: 6}); r.Status != StatusCompleted {
			t.Fatalf("after completion: %+v", r)
		}
	}

	signer, verifier := authntest.Keys(t)
	h := NewHandler(svc)
	serveAs := func(role auth.Role, uid int64, fn http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
		r.Header.Set("Authorization", authntest.Bearer(t, signer, uid, string(role)))
		w := httptest.NewRecorder()
		auth.RequireAccessToken(verifier)(fn).ServeHTTP(w, r)
		return w
	}

	req := httptest.NewRequest(http.MethodPost, "/api/affairs/requests", bytes.NewBufferString(`{"request_type_code":"MILITARY_POSTPONEMENT","purpose":"  cần hồ sơ  "}`))
	w := serveAs(auth.RoleStudent, student2ID, h.Submit, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("Handler.Submit status = %d, want 201", w.Code)
	}
	var submitted Request
	if err := json.Unmarshal(w.Body.Bytes(), &submitted); err != nil {
		t.Fatal(err)
	}
	if submitted.Purpose != "cần hồ sơ" || submitted.RequestType != TypeMilitaryPostponement {
		t.Fatalf("submitted = %+v", submitted)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/mine", nil)
	if w := serveAs(auth.RoleStudent, student2ID, h.Mine, req); w.Code != http.StatusOK {
		t.Fatalf("Handler.Mine status = %d, want 200", w.Code)
	}

	idStr := strconv.FormatInt(submitted.ID, 10)
	byUUID := httptest.NewRequest(http.MethodGet, "/api/affairs/requests/"+submitted.PublicID, nil)
	byUUID.SetPathValue("id", submitted.PublicID)
	if w := serveAs(auth.RoleStudent, student2ID, h.Get, byUUID); w.Code != http.StatusOK {
		t.Fatalf("Get by public ID status = %d (%s)", w.Code, w.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/"+idStr, nil)
	req.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleStudent, student1ID, h.Get, req); w.Code != http.StatusForbidden {
		t.Fatalf("Handler.Get other student status = %d, want 403", w.Code)
	}

	req = httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/"+idStr, bytes.NewBufferString(`{"status":"UNDER_REVIEW","version":1}`))
	req.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleAffairsStaff, staffID, h.Review, req); w.Code != http.StatusOK {
		t.Fatalf("Handler.Review status = %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/"+idStr, bytes.NewBufferString(`{"status":"REJECTED","version":1,"reason":"Need letter"}`))
	req.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleAffairsStaff, staffID, h.Review, req); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), `"version":2`) {
		t.Fatalf("Handler.Review stale status = %d %s, want 409 with the current version", w.Code, w.Body)
	}
	req = httptest.NewRequest(http.MethodPut, "/api/affairs/requests/"+idStr, bytes.NewBufferString(`{"purpose":"More","version":2}`))
	req.SetPathValue("id", idStr)
	if w := serveAs(auth.RoleStudent, student2ID, h.Revise, req); w.Code != http.StatusConflict {
		t.Fatalf("Handler.Revise while under review status = %d, want 409", w.Code)
	}

	// The database refuses a transition SM-03 does not allow.
	for _, from := range []*string{nil, new("SUBMITTED"), new("REJECTED")} {
		_, err := pool.Exec(ctx, `
			INSERT INTO document_request_events (document_request_id, actor_id, from_status, to_status, comment)
			VALUES ($1, $2, $3, 'APPROVED', 'valid reason')`, submitted.ID, staffID, from)
		var constraint *pgconn.PgError
		if !errors.As(err, &constraint) || constraint.ConstraintName != "document_request_events_new_transition_check" {
			t.Fatalf("database accepted or misclassified invalid history transition: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, "UPDATE request_types SET is_active = false WHERE code = 'OFFICIAL_TRANSCRIPT'"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, student1, SubmitInput{RequestType: TypeOfficialTranscript, Purpose: "Inactive type"}); err == nil {
		t.Fatal("submitted an inactive request type")
	} else if validation := new(ValidationError); !errors.As(err, &validation) {
		t.Fatalf("inactive type error = %v, want a validation error", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE request_types SET required_evidence = '{"fields":["issue_date","expiry_date"],"attachment":true}' WHERE code = 'OTHER'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, student1, SubmitInput{RequestType: TypeOther, Purpose: "Needs evidence"}); err == nil {
		t.Fatal("request accepted without required type evidence")
	}
	firstFile := []byte("%PDF-1.7\n% synthetic evidence")
	input := SubmitInput{RequestType: TypeOther, Purpose: "Type-specific evidence", IdempotencyKey: "evidence-retry",
		Fields:      map[string]string{"issue_date": "2026-11-01", "expiry_date": "2026-12-01"},
		Attachments: []AttachmentInput{{OriginalName: "evidence.pdf", MIMEType: "application/pdf", Content: firstFile}},
	}
	withEvidence, err := svc.Submit(ctx, student1, input)
	if err != nil || withEvidence.TrackingCode == "" || len(withEvidence.Revisions) != 1 ||
		len(withEvidence.Revisions[0].Attachments) != 1 || withEvidence.Revisions[0].Fields["issue_date"] != "2026-11-01" {
		t.Fatalf("submission evidence = %+v, %v", withEvidence, err)
	}
	if again, err := svc.Submit(ctx, student1, input); err != nil || again.ID != withEvidence.ID || len(again.History) != 1 {
		t.Fatalf("same idempotency key = %+v, %v", again, err)
	}
	input.Purpose = "A different purpose"
	if _, err := svc.Submit(ctx, student1, input); !errors.Is(err, ErrRequestKeyReuse) {
		t.Fatalf("different content with same key = %v", err)
	}
	fileID := withEvidence.Revisions[0].Attachments[0].PublicID
	for _, actor := range []struct {
		id     int64
		status int
	}{{student1ID, http.StatusOK}, {student2ID, http.StatusNotFound}} {
		req = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/"+withEvidence.TrackingCode+"/attachments/"+fileID, nil)
		req.SetPathValue("id", withEvidence.TrackingCode)
		req.SetPathValue("attachment", fileID)
		w := serveAs(auth.RoleStudent, actor.id, h.Attachment, req)
		if w.Code != actor.status || (w.Code == http.StatusOK && !bytes.Equal(w.Body.Bytes(), firstFile)) {
			t.Fatalf("evidence download status = %d, want %d (%s)", w.Code, actor.status, w.Body.String())
		}
	}
	if _, err := svc.Review(ctx, staff, withEvidence.ID, ReviewInput{Status: StatusUnderReview, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Review(ctx, staff, withEvidence.ID, ReviewInput{Status: StatusRequiresInformation, Version: 2, Reason: "New evidence"}); err != nil {
		t.Fatal(err)
	}
	revised, err := svc.Revise(ctx, student1, withEvidence.ID, ReviseInput{
		Purpose: "Revised evidence", Version: 3, Fields: input.Fields,
		Attachments: []AttachmentInput{{OriginalName: "revision.pdf", MIMEType: "application/pdf", Content: []byte("%PDF-1.7\n% updated")}},
	})
	if err != nil || len(revised.Revisions) != 2 || revised.Revisions[0].Attachments[0].PublicID != fileID ||
		revised.Revisions[1].Attachments[0].PublicID == fileID {
		t.Fatalf("evidence history after revision = %+v, %v", revised, err)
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
