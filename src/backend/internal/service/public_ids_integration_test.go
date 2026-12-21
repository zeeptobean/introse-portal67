package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
)

func databaseBefore(t *testing.T, legacy, service string) string {
	t.Helper()
	before := t.TempDir()
	if err := os.CopyFS(before, os.DirFS("../../db")); err != nil {
		t.Fatal(err)
	}
	for _, part := range []struct{ dir, firstNew string }{
		{"migrations", legacy},
		{"services", service},
	} {
		files, err := filepath.Glob(filepath.Join(before, part.dir, "*.sql"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range files {
			if filepath.Base(path) >= part.firstNew {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return before
}

func TestPublicIDBackfillAndLegacyReplay(t *testing.T) {
	before := databaseBefore(t, "00022_request_integrity.sql", "00018_request_integrity.sql")
	ctx, pool, dsn := serviceTestDBFrom(t, before)
	if _, err := pool.Exec(ctx, `
		UPDATE identity.users SET full_name = full_name || ' Updated' WHERE id = 1;
		INSERT INTO affairs.document_request_events (document_request_id, actor_id, from_status, to_status, comment)
		SELECT id, 5, 'SUBMITTED', 'APPROVED', 'legacy decision' FROM affairs.document_requests WHERE status = 'SUBMITTED';
		INSERT INTO public.document_request_events (document_request_id, actor_id, from_status, to_status, comment)
		SELECT id, 5, 'SUBMITTED', 'APPROVED', 'legacy decision' FROM public.document_requests WHERE status = 'SUBMITTED';`); err != nil {
		t.Fatal(err)
	}
	retained := loadEvent(t, ctx, pool, "identity", "identity.user.upserted")
	if err := Migrate(ctx, dsn, "../../db", true, nil); err != nil {
		t.Fatal(err)
	}
	var oldHistory int
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM affairs.document_request_events WHERE comment = 'legacy decision')
			+ (SELECT count(*) FROM public.document_request_events WHERE comment = 'legacy decision')`).Scan(&oldHistory); err != nil || oldHistory != 2 {
		t.Fatalf("legacy history count = %d, %v", oldHistory, err)
	}
	var accountUUID string
	var accountVersion int64
	if err := pool.QueryRow(ctx, "SELECT public_id::text, version FROM identity.users WHERE id = 1").
		Scan(&accountUUID, &accountVersion); err != nil || accountVersion != retained.Aggregate.Version {
		t.Fatalf("account backfill = %s, %d, %v; want version %d", accountUUID, accountVersion, err, retained.Aggregate.Version)
	}
	if _, err := uuid.Parse(accountUUID); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"SELECT count(*) FROM registration.users p JOIN identity.users o USING (id) WHERE p.public_id IS DISTINCT FROM o.public_id",
		"SELECT count(*) FROM grades.sections p JOIN academic.sections o USING (id) WHERE p.public_id IS DISTINCT FROM o.public_id",
		"SELECT count(*) FROM grades.enrollments p JOIN registration.enrollments o USING (id) WHERE p.public_id IS DISTINCT FROM o.public_id",
	} {
		var mismatches int
		if err := pool.QueryRow(ctx, query).Scan(&mismatches); err != nil || mismatches != 0 {
			t.Fatalf("UUID projection mismatches = %d, %v for %s", mismatches, err, query)
		}
	}
	if _, err := pool.Exec(ctx, "UPDATE identity.users SET public_id = uuidv7() WHERE id = 1"); err == nil {
		t.Fatal("owner UUID changed")
	}

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL search_path TO registration"); err != nil {
			return err
		}
		return projections.User(ctx, tx, retained)
	})
	if err != nil {
		t.Fatal(err)
	}
	var projected string
	if err := pool.QueryRow(ctx, "SELECT public_id::text FROM registration.users WHERE id = 1").
		Scan(&projected); err != nil || projected != accountUUID {
		t.Fatalf("legacy event changed projected UUID = %s, %v", projected, err)
	}

	fresh := loadEvent(t, ctx, pool, "registration", "registration.enrollment.snapshot")
	var value struct {
		PublicID string `json:"public_id"`
	}
	if err := json.Unmarshal(fresh.Data, &value); err != nil || value.PublicID == "" {
		t.Fatalf("snapshot public ID = %q, %v", value.PublicID, err)
	}
}

func TestStableEnrollmentUpgrade(t *testing.T) {
	before := databaseBefore(t, "00030_stable_enrollment.sql", "00027_stable_enrollment.sql")
	ctx, pool, dsn := serviceTestDBFrom(t, before)
	if _, err := pool.Exec(ctx, `
		INSERT INTO registration.enrollments (student_id, section_id, status, registered_at, cancelled_at)
		SELECT 1, 9, 'cancelled', now() - n * interval '1 day', now() FROM generate_series(1,2) n;
		INSERT INTO registration.registration_windows
		SELECT id, 'STANDARD', 2024, registration_opens_at, registration_closes_at, registration_closes_at, 'SUSPENDED'
		FROM registration.terms WHERE code = '2026-2';
		INSERT INTO grades.grade_sheets (section_id) VALUES (9);
		INSERT INTO grades.grade_components VALUES (9, 'Quiz', 10000);
		INSERT INTO grades.enrollments (id, student_id, section_id, status, registered_at, version)
		OVERRIDING SYSTEM VALUE VALUES (9000, 1, 9, 'enrolled', now(), 1);
		INSERT INTO grades.component_grades (section_id, enrollment_id, component_name, score, graded_by)
		SELECT 9, 9000, 'Quiz', 8.2, lecturer_id FROM grades.sections WHERE id = 9;`); err != nil {
		t.Fatal(err)
	}
	var ids []string
	if err := pool.QueryRow(ctx, `SELECT array_agg(public_id::text ORDER BY registered_at DESC)
		FROM registration.enrollments WHERE student_id = 1 AND section_id = 9`).Scan(&ids); err != nil || len(ids) != 2 {
		t.Fatalf("attempts before upgrade: %v, %v", ids, err)
	}
	for range 2 {
		if err := Migrate(ctx, dsn, "../../db", true, nil); err != nil {
			t.Fatal(err)
		}
	}
	var preserved bool
	err := pool.QueryRow(ctx, `
		SELECT count(*) = 2 AND bool_and(CASE WHEN historical THEN public_id::text = $2 ELSE public_id::text = $1 END)
			AND (SELECT status FROM registration.registration_windows) = 'SUSPENDED'
			AND EXISTS (SELECT FROM grades.component_grades WHERE enrollment_id = 9000 AND score = 8.2 AND enrollment_version = 1)
		FROM registration.enrollments WHERE student_id = 1 AND section_id = 9`, ids[0], ids[1]).Scan(&preserved)
	if err != nil || !preserved {
		t.Fatalf("upgrade changed enrollment identities, window or draft: %v, %v", preserved, err)
	}
}
