package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestLecturerDirectoryBeforeFirstAssignment(t *testing.T) {
	ctx, db, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Academic)
	const path = "/api/academic/lecturers"
	call(1, "STUDENT", "GET", path, "", 403)
	call(3, "LECTURER", "GET", path, "", 403)
	call(5, "AFFAIRS_STAFF", "GET", path, "", 403)

	var id string
	if err := db.QueryRow(ctx, `INSERT INTO identity.users (institutional_id,full_name,email,role,date_of_birth,password_hash)
 VALUES ('NEWFAC','New Lecturer','newfaculty@portal67.test','LECTURER','1980-01-01','unused') RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	academic := domainPool(t, ctx, dsn, routing.Academic)
	project := func(kind string) {
		t.Helper()
		event := loadEvent(t, ctx, db, "identity", kind)
		if err := pgx.BeginFunc(ctx, academic, func(tx pgx.Tx) error { return projections.User(ctx, tx, event) }); err != nil {
			t.Fatal(err)
		}
	}
	project("identity.user.upserted")
	body := call(6, "ACADEMIC_STAFF", "GET", path, "", 200)
	var rows []map[string]string
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if len(row) != 3 || row["id"] == "1" {
			t.Fatalf("unexpected directory entry: %v", row)
		}
		if row["id"] == id && row["institutional_id"] == "NEWFAC" && row["full_name"] == "New Lecturer" {
			found = true
		}
	}
	if !found {
		t.Fatalf("unassigned lecturer missing: %s", body)
	}
	assignment := fmt.Sprintf(`{"lecturers":[{"lecturer_id":"%s","role":"PRIMARY"}]}`, id)
	saved := call(6, "ACADEMIC_STAFF", "POST", "/api/academic/sections/1/lecturers", assignment, 200)
	if !strings.Contains(saved, "New Lecturer") {
		t.Fatal(saved)
	}
	if _, err := db.Exec(ctx, "UPDATE identity.users SET is_active=false WHERE institutional_id='NEWFAC'"); err != nil {
		t.Fatal(err)
	}
	project("identity.user.deactivated")
	if got := call(6, "ACADEMIC_STAFF", "GET", path, "", 200); strings.Contains(got, "NEWFAC") {
		t.Fatalf("inactive lecturer in directory: %s", got)
	}
}
