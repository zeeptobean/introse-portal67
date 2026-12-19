package service

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestAcademicProfilesAfterSplit checks the profile tables in the academic
// schema: seeded profiles keep their details, a rerun of the migration
// changes nothing, an account created after the split gets a profile, and
// only the academic role may use the tables.
func TestAcademicProfilesAfterSplit(t *testing.T) {
	ctx, pool, _ := serviceTestDB(t)

	var advisor, phone, track string
	if err := pool.QueryRow(ctx, `
		SELECT a.institutional_id, s.contact_phone, p.program_type
		FROM academic.students s
		JOIN academic.users u ON u.id = s.id
		JOIN academic.users a ON a.id = s.advisor_id
		JOIN academic.programs p ON p.id = s.program_id
		WHERE u.institutional_id = '24120001'`).Scan(&advisor, &phone, &track); err != nil {
		t.Fatal(err)
	}
	if advisor != "GV0001" || phone != "0901000001" || track != "STANDARD" {
		t.Fatalf("seeded profile = advisor %s, phone %s, track %s", advisor, phone, track)
	}
	var missing int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM identity.users u
		WHERE (u.role = 'STUDENT' AND NOT EXISTS (SELECT 1 FROM academic.students WHERE id = u.id))
			OR (u.role = 'LECTURER' AND NOT EXISTS (SELECT 1 FROM academic.lecturers WHERE id = u.id))`).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Fatalf("%d accounts have no profile", missing)
	}

	// An account that only identity and the academic directory know, as one
	// created after the split would be.
	var newStudent int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO identity.users (email, password_hash, institutional_id, full_name, date_of_birth, role,
			program_track, cohort_year)
		VALUES ('late@portal67.test', 'unused', '25120009', 'Late Student', '2007-01-01', 'STUDENT',
			'PROJECT_BASED', 2025)
		RETURNING id`).Scan(&newStudent); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO academic.users (id, institutional_id, full_name, email, role, is_active, version)
		VALUES ($1, '25120009', 'Late Student', 'late@portal67.test', 'STUDENT', true, 1)`, newStudent); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../db/services/00015_academic_organization.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(migration), "-- +goose Down")
	if _, err := pool.Exec(ctx, up); err != nil {
		t.Fatalf("rerun the migration: %v", err)
	}
	var cohort int
	if err := pool.QueryRow(ctx, `
		SELECT s.cohort_year, p.program_type FROM academic.students s
		JOIN academic.programs p ON p.id = s.program_id WHERE s.id = $1`, newStudent).Scan(&cohort, &track); err != nil {
		t.Fatal(err)
	}
	if cohort != 2025 || track != "PROJECT_BASED" {
		t.Fatalf("new profile = cohort %d, track %s", cohort, track)
	}
	if err := pool.QueryRow(ctx, `
		SELECT s.contact_phone FROM academic.students s JOIN academic.users u ON u.id = s.id
		WHERE u.institutional_id = '24120001'`).Scan(&phone); err != nil || phone != "0901000001" {
		t.Fatalf("rerun changed a seeded profile: phone %q, %v", phone, err)
	}

	asRole := func(service, query string) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{"portal67_" + service}.Sanitize()); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, query)
			return err
		})
	}
	if err := asRole("academic", `UPDATE academic.students SET contact_address = 'HCMC'`); err != nil {
		t.Fatalf("academic role cannot update profiles: %v", err)
	}
	if err := asRole("academic", `INSERT INTO academic.faculties (faculty_code, faculty_name) VALUES ('MATH', 'Mathematics')`); err != nil {
		t.Fatalf("academic role cannot add a faculty: %v", err)
	}
	var permissionErr *pgconn.PgError
	if err := asRole("registration", "SELECT 1 FROM academic.students"); !errors.As(err, &permissionErr) || permissionErr.Code != "42501" {
		t.Fatalf("registration role read academic profiles or returned the wrong error: %v", err)
	}
}
