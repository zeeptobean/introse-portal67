package service

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/projections"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestDemoExamSittings(t *testing.T) {
	ctx, db, dsn := serviceTestDB(t)
	rows, err := db.Query(ctx, "SELECT payload FROM academic.outbox WHERE type = 'academic.exam.upserted'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	registration := domainPool(t, ctx, dsn, routing.Registration)
	apply := projections.For(routing.Registration)[routing.Academic]
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		var event events.Event
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatal(err)
		}
		if err := pgx.BeginFunc(ctx, registration, func(tx pgx.Tx) error {
			return apply(ctx, tx, event)
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	call := domainRequest(t, ctx, dsn, routing.Registration)
	for _, tc := range []struct {
		student int64
		want    int
	}{{1, 1}, {2, 0}} {
		body := call(tc.student, "STUDENT", http.MethodGet, "/api/registration/me/exams", "", 200)
		for _, label := range []string{"Deferred final", "Retake final"} {
			if strings.Count(body, label) != tc.want {
				t.Errorf("student %d: want %d %q in %s", tc.student, tc.want, label, body)
			}
		}
	}
}
