package service

import (
	"errors"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/academics"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

// TestSectionLecturerProjection checks that academic publishes teaching
// assignments and that grades authorizes grade entry from its projection.
func TestSectionLecturerProjection(t *testing.T) {
	ctx, pool, dsn := serviceTestDB(t)
	gradesDSN, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid split test database configuration")
	}
	gradesDSN.User = url.UserPassword("portal67_grades", testGradesPassword)
	gradesPool, err := OpenDB(ctx, gradesDSN.String(), routing.Grades)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gradesPool.Close)
	gradesAPI := academics.NewService(academics.NewStore(gradesPool))
	apply := func(service string, event events.Event) {
		t.Helper()
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{"portal67_" + service}.Sanitize()); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "SET LOCAL search_path TO "+pgx.Identifier{service}.Sanitize()); err != nil {
				return err
			}
			return projections.For(service)["academic"](ctx, tx, event)
		})
		if err != nil {
			t.Fatalf("%s projection of %s: %v", service, event.Type, err)
		}
	}

	// The migration gives every section its primary assignment in academic
	// and in the grades projection.
	var unassigned int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM academic.sections s
		WHERE NOT EXISTS (SELECT 1 FROM academic.section_lecturers a
				WHERE a.section_id = s.id AND a.lecturer_id = s.lecturer_id AND a.role = 'PRIMARY')
			OR NOT EXISTS (SELECT 1 FROM grades.section_lecturers g
				WHERE g.section_id = s.id AND g.lecturer_id = s.lecturer_id AND g.role = 'PRIMARY')`).Scan(&unassigned); err != nil {
		t.Fatal(err)
	}
	if unassigned != 0 {
		t.Fatalf("%d sections have no PRIMARY assignment", unassigned)
	}

	var sectionID, taID int64
	if err := pool.QueryRow(ctx, `
		SELECT s.id, u.id FROM academic.sections s
		JOIN academic.users u ON u.role = 'LECTURER' AND u.id <> s.lecturer_id
		ORDER BY s.id, u.id LIMIT 1`).Scan(&sectionID, &taID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO academic.section_lecturers (section_id, lecturer_id, role) VALUES ($1, $2, 'TA')`,
		sectionID, taID); err != nil {
		t.Fatal(err)
	}
	upserted := loadEvent(t, ctx, pool, "academic", "academic.section_lecturer.upserted")
	apply("grades", upserted)
	apply("registration", upserted) // registration does not project assignments
	if _, err := gradesAPI.Roster(ctx, taID, sectionID); err != nil {
		t.Fatalf("Roster(TA) error = %v", err)
	}
	grade := []academics.GradeInput{{EnrollmentID: 1, Score: 5}}
	if _, err := gradesAPI.SaveGrades(ctx, taID, sectionID, grade); !errors.Is(err, academics.ErrGradingNotAllowed) {
		t.Fatalf("SaveGrades(TA) error = %v, want ErrGradingNotAllowed", err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM academic.section_lecturers WHERE section_id = $1 AND lecturer_id = $2`,
		sectionID, taID); err != nil {
		t.Fatal(err)
	}
	deleted := loadEvent(t, ctx, pool, "academic", "academic.section_lecturer.deleted")
	if deleted.Aggregate.Version <= upserted.Aggregate.Version {
		t.Fatalf("deleted version %d is not after upserted version %d", deleted.Aggregate.Version, upserted.Aggregate.Version)
	}
	apply("grades", deleted)
	if _, err := gradesAPI.Roster(ctx, taID, sectionID); !errors.Is(err, academics.ErrNotAssigned) {
		t.Fatalf("Roster(removed TA) error = %v, want ErrNotAssigned", err)
	}
}
