package service

import (
	"encoding/json"
	"fmt"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
	"strings"
	"testing"
)

func pa5ID(t *testing.T, response string) string {
	t.Helper()
	var obj struct{ ID string }
	if err := json.Unmarshal([]byte(response), &obj); err != nil || obj.ID == "" {
		t.Fatalf("missing identifier: %v", err)
	}
	return obj.ID
}

func TestPA5PaymentLifecycle(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Affairs)
	const base = "/api/affairs/staff/"
	const pay = base + "payments"
	const staff = "AFFAIRS_STAFF"
	const input = `{"student_id":"1","term_id":"1","amount_vnd":1000}`
	balance := func() int64 {
		var bill struct {
			Paid    int64 `json:"paid_vnd"`
			Balance int64 `json:"balance_vnd"`
			Charged int64 `json:"charged_vnd"`
		}
		data := call(1, "STUDENT", "GET", "/api/affairs/me/tuition?term_id=1", "", 200)
		if json.Unmarshal([]byte(data), &bill) != nil || bill.Charged-bill.Paid != bill.Balance {
			t.Fatal("inconsistent totals")
		}
		return bill.Paid
	}
	initial := balance()
	call(1, "STUDENT", "POST", pay, input, 403)
	call(6, "ACADEMIC_STAFF", "POST", pay, input, 403)
	call(5, staff, "POST", pay, "{}", 400)
	for _, amount := range []int{0, -1, 1000000001} {
		call(5, staff, "POST", pay, strings.Replace(input, "1000", fmt.Sprint(amount), 1), 400)
	}
	id := pa5ID(t, call(5, staff, "POST", pay, input, 201))
	if balance() != initial+1000 {
		t.Fatal("recorded payment missing")
	}
	path := pay + "/" + id
	call(1, "STUDENT", "PATCH", path, `{"status":"voided"}`, 403)
	call(5, staff, "PATCH", path, `{"status":"voided"}`, 200)
	call(5, staff, "PATCH", path, `{"amount_vnd":300}`, 409)
	if balance() != initial {
		t.Fatal("void did not restore balance")
	}
	replacement := pa5ID(t, call(5, staff, "POST", pay, strings.Replace(input, "1000", "900", 1), 201))
	if id == replacement || balance() != initial+900 {
		t.Fatal("replacement not accounted for exactly once")
	}
}

func TestPA5RequestOwnershipAndHistory(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Affairs)
	const base = "/api/affairs/requests"
	const staff = "AFFAIRS_STAFF"
	submit := func(purpose string, want int) string {
		return call(1, "STUDENT", "POST", base, fmt.Sprintf(`{"request_type_code":"OFFICIAL_TRANSCRIPT","purpose":"%s"}`, purpose), want)
	}
	submit("", 400)
	submit(strings.Repeat("x", 1001), 400)
	submit(strings.Repeat("x", 1000), 201)
	path := base + "/" + pa5ID(t, submit("A", 201))
	call(2, "STUDENT", "GET", path, "", 403)
	call(1, "STUDENT", "PATCH", path, `{"status":"APPROVED","version":1}`, 403)
	review := func(status string, version, want int) {
		call(5, staff, "PATCH", path, fmt.Sprintf(`{"status":"%s","version":%d,"reason":"Verification"}`, status, version), want)
	}
	review("UNDER_REVIEW", 1, 200)
	review("APPROVED", 1, 409)
	review("REQUIRES_INFORMATION", 2, 200)
	call(1, "STUDENT", "PUT", path, `{"purpose":"Updated purpose","version":3}`, 200)
	review("UNDER_REVIEW", 4, 200)
	review("APPROVED", 5, 200)
	review("COMPLETED", 6, 200)
	var item struct {
		Status  string
		History []json.RawMessage
	}
	data := call(1, "STUDENT", "GET", path, "", 200)
	if json.Unmarshal([]byte(data), &item) != nil || item.Status != "COMPLETED" || len(item.History) != 7 {
		t.Fatalf("final status %s with %d events", item.Status, len(item.History))
	}
}
