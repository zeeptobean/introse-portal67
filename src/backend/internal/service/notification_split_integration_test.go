package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/notification"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
)

func TestNotificationReadStateIsRecipientScoped(t *testing.T) {
	ctx, pool, dsn := serviceTestDB(t)
	id, private := uuid.NewString(), uuid.NewString()
	if _, err := pool.Exec(ctx, `
		INSERT INTO notification.notifications (event_id, recipient_id, kind, subject_id, message, occurred_at)
		VALUES ($1::text::uuid, 1, 'test', '1', 'First', now()),
			($1::text::uuid, 2, 'test', '1', 'Second', now()),
			($2::text::uuid, 2, 'test', '2', 'Private', now())`, id, private); err != nil {
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["role"] = "portal67_notification"
	config.ConnConfig.RuntimeParams["search_path"] = "notification"
	projected, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(projected.Close)
	signer, verifier := authntest.Keys(t)
	backend := app.NewDomainHandler(routing.Notification, projected, verifier, nil)
	request := func(method, path string, who int64) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", authntest.Bearer(t, signer, who, "STUDENT"))
		w := httptest.NewRecorder()
		backend.ServeHTTP(w, req)
		return w
	}
	if got := request(http.MethodPatch, "/api/affairs/notifications/"+private+"/read", 1); got.Code != http.StatusNotFound {
		t.Fatalf("other recipient status = %d (%s)", got.Code, got.Body.String())
	}
	var initial notification.Item
	for i := range 2 {
		w := request(http.MethodPatch, "/api/affairs/notifications/"+id+"/read", 1)
		var item notification.Item
		if err := json.Unmarshal(w.Body.Bytes(), &item); err != nil || w.Code != http.StatusOK || item.ReadAt == nil {
			t.Fatalf("read status = %d (%s), %v", w.Code, w.Body.String(), err)
		}
		if i == 0 {
			initial = item
		} else if !initial.ReadAt.Equal(*item.ReadAt) {
			t.Fatal("replayed read changed the original timestamp")
		}
	}
	for _, path := range []string{"/api/notifications/mine", "/api/affairs/notifications/mine"} {
		w := request(http.MethodGet, path, 2)
		var items []notification.Item
		if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || w.Code != http.StatusOK || len(items) != 2 {
			t.Fatalf("recipient list = %d (%s), %v", w.Code, w.Body.String(), err)
		}
		for _, item := range items {
			if item.ReadAt != nil {
				t.Fatal("another recipient's notification was marked read")
			}
		}
	}
}
