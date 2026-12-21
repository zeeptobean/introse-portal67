package academics

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// TestOrganizationMigrationGivesAccountsProfiles upgrades a database that
// already has accounts and checks that every student and lecturer gets the
// PA3 profile, and that the profile tables enforce the PA3 rules.
func TestOrganizationMigrationGivesAccountsProfiles(t *testing.T) {
	ctx, pool := emptyTestDB(t)
	const organization = "00019_academic_organization.sql"
	applyMigrations(t, ctx, pool, func(name string) bool { return name < organization })
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role,
			program_track, cohort_year)
		VALUES
			('s1@example.test', 'unused', '23120001', 'Standard Student', '2005-01-01', 'STUDENT', 'STANDARD', 2023),
			('s2@example.test', 'unused', '24120002', 'Project Student', '2006-01-01', 'STUDENT', 'PROJECT_BASED', 2024),
			('s3@example.test', 'unused', 'X0003', 'No Cohort', '2006-01-01', 'STUDENT', NULL, NULL),
			('l1@example.test', 'unused', 'GV0001', 'A Lecturer', '1980-01-01', 'LECTURER', NULL, NULL),
			('a1@example.test', 'unused', 'NV0001', 'A Staff', '1980-01-01', 'AFFAIRS_STAFF', NULL, NULL)`); err != nil {
		t.Fatal(err)
	}
	applyMigrations(t, ctx, pool, func(name string) bool { return name >= organization })

	rows, err := pool.Query(ctx, `
		SELECT u.institutional_id, p.program_type, s.cohort_year, s.academic_status
		FROM students s JOIN users u ON u.id = s.id JOIN programs p ON p.id = s.program_id
		ORDER BY u.institutional_id`)
	if err != nil {
		t.Fatal(err)
	}
	type profile struct {
		id, track, status string
		cohort            int
	}
	var got []profile
	for rows.Next() {
		var p profile
		if err := rows.Scan(&p.id, &p.track, &p.cohort, &p.status); err != nil {
			t.Fatal(err)
		}
		got = append(got, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	var thisYear int
	if err := pool.QueryRow(ctx, "SELECT extract(year FROM now())::int").Scan(&thisYear); err != nil {
		t.Fatal(err)
	}
	want := []profile{
		{"23120001", "STANDARD", "ACTIVE", 2023},
		{"24120002", "PROJECT_BASED", "ACTIVE", 2024},
		{"X0003", "STANDARD", "ACTIVE", thisYear},
	}
	if len(got) != len(want) {
		t.Fatalf("student profiles = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("student profile %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	var lecturers, staffProfiles int
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM lecturers l JOIN departments d ON d.id = l.department_id
				JOIN faculties f ON f.id = d.faculty_id WHERE f.faculty_code = 'FIT'),
			(SELECT count(*) FROM users u WHERE u.role NOT IN ('STUDENT', 'LECTURER')
				AND (EXISTS (SELECT 1 FROM students WHERE id = u.id) OR EXISTS (SELECT 1 FROM lecturers WHERE id = u.id)))`,
	).Scan(&lecturers, &staffProfiles); err != nil {
		t.Fatal(err)
	}
	if lecturers != 1 || staffProfiles != 0 {
		t.Fatalf("lecturer profiles = %d, staff profiles = %d; want 1 and 0", lecturers, staffProfiles)
	}

	var terms map[string]int
	rows, err = pool.Query(ctx, "SELECT code, terms_per_year FROM program_types")
	if err != nil {
		t.Fatal(err)
	}
	terms = map[string]int{}
	for rows.Next() {
		var code string
		var n int
		if err := rows.Scan(&code, &n); err != nil {
			t.Fatal(err)
		}
		terms[code] = n
	}
	if terms["STANDARD"] != 2 || terms["PROJECT_BASED"] != 3 || len(terms) != 2 {
		t.Fatalf("program types = %v", terms)
	}

	for name, query := range map[string]string{
		"terms per year must follow the track":  "UPDATE program_types SET terms_per_year = 3 WHERE code = 'STANDARD'",
		"academic status must be a PA3 value":   "UPDATE students SET academic_status = 'EXPELLED'",
		"advisor must be a lecturer":            "UPDATE students SET advisor_id = id",
		"cohort must be a plausible year":       "UPDATE students SET cohort_year = 1999",
		"profile must belong to an account":     "INSERT INTO lecturers (id, department_id) SELECT 999999, id FROM departments",
		"faculty codes must be unique":          "INSERT INTO faculties (faculty_code, faculty_name) VALUES ('FIT', 'Again')",
		"program type must be a known track":    "INSERT INTO programs (program_code, program_name, program_type, faculty_id) SELECT 'X', 'X', 'EVENING', id FROM faculties",
		"department must belong to a faculty":   "INSERT INTO departments (faculty_id, department_code, department_name) VALUES (999999, 'X', 'X')",
		"managing unit must be a known office":  "UPDATE program_types SET managing_unit = 'OTHER'",
		"a program type outside PA3 is refused": "INSERT INTO program_types VALUES ('EVENING', 2, 'PHONG_DAO_TAO')",
	} {
		var pgErr *pgconn.PgError
		if _, err := pool.Exec(ctx, query); !errors.As(err, &pgErr) || (pgErr.Code[:2] != "23") {
			t.Errorf("%s: got %v, want an integrity violation", name, err)
		}
	}

	// A student keeps contact details and may have an advisor.
	if _, err := pool.Exec(ctx, `
		UPDATE students SET contact_phone = '0900000000', contact_address = 'HCMC',
			advisor_id = (SELECT id FROM lecturers LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
}
