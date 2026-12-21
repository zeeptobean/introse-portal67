package service

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

// Upgrade the schema from the merge of PR 17, with real active and graded
// attempts present. No relay runs while these transactions contend.
func TestAttemptGuardUpgradeAndContention(t *testing.T) {
	before := databaseBefore(t, "00032", "00029")
	ctx, admin, dsn := serviceTestDBFrom(t, before)
	if err := Migrate(ctx, dsn, "../../db", true, nil); err != nil {
		t.Fatal(err)
	}
	var missing int
	if err := admin.QueryRow(ctx, `
 SELECT count(*) FROM registration.enrollments r
 LEFT JOIN grades.grades g ON g.enrollment_id=r.id AND g.enrollment_version=r.version
 LEFT JOIN portal67_events.active_attempts a ON a.enrollment_id=r.id AND a.attempt=r.version
 WHERE (r.status='enrolled' AND a.published IS DISTINCT FROM (g.enrollment_id IS NOT NULL))
    OR (r.status<>'enrolled' AND a.enrollment_id IS NOT NULL)`).Scan(&missing); err != nil || missing != 0 {
		t.Fatalf("inconsistent backfill %d: %v", missing, err)
	}
	registration := domainPool(t, ctx, dsn, routing.Registration)
	grades := domainPool(t, ctx, dsn, routing.Grades)
	for _, owner := range []string{routing.Registration, routing.Grades} {
		if _, err := domainPool(t, ctx, dsn, owner).Exec(ctx, "SELECT * FROM portal67_events.active_attempts"); err == nil {
			t.Fatalf("%s can read private attempts", owner)
		}
	}
	var id int64
	if err := admin.QueryRow(ctx, `
 SELECT id FROM grades.enrollments e WHERE status='enrolled'
 AND NOT EXISTS(SELECT 1 FROM grades.grades g WHERE g.enrollment_id=e.id) ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	const drop = `UPDATE enrollments SET status='cancelled',cancelled_at=now(),version=version+1 WHERE id=$1`
	const publish = `INSERT INTO grades(enrollment_id,enrollment_version,score,graded_by) SELECT id,version,9,6 FROM enrollments WHERE id=$1`
	for _, first := range []string{"publish", "drop"} {
		t.Run(first, func(t *testing.T) {
			left, right, a, b := grades, registration, publish, drop
			if first == "drop" {
				left, right, a, b = registration, grades, drop, publish
			}
			tx, err := left.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if tag, err := tx.Exec(ctx, a, id); err != nil || tag.RowsAffected() != 1 {
				t.Fatalf("first statement %v: %v", tag, err)
			}
			other, err := right.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Rollback(ctx)
			if _, err := other.Exec(ctx, "SET LOCAL lock_timeout='150ms'"); err != nil {
				t.Fatal(err)
			}
			_, err = other.Exec(ctx, b, id)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
				t.Fatalf("second statement did not wait on first: %v", err)
			}
			if err := tx.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			retry, err := right.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer retry.Rollback(ctx)
			if tag, err := retry.Exec(ctx, b, id); err != nil || tag.RowsAffected() != 1 {
				t.Fatalf("retry after rollback %v: %v", tag, err)
			}
		})
	}
}
