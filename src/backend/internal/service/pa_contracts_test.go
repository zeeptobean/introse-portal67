package service

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPAContracts(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	identity := domainPool(t, ctx, dsn, "identity")
	if _, err := identity.Exec(ctx, "UPDATE users SET institutional_id='24129999' WHERE id=1"); err == nil {
		t.Fatal("mutable MSSV")
	}
	docs := domainRequest(t, ctx, dsn, "affairs")
	if !strings.Contains(docs(1, "STUDENT", "GET", "/api/affairs/request-types", "", 200), "issue_date") {
		t.Fatal("no template")
	}
	path := "/api/affairs/requests"
	docs(1, "STUDENT", "POST", path, `{"request_type_code":"ENGLISH_CERTIFICATE","purpose":"proof"}`, 400)
	var req struct{ ID string }
	if err := json.Unmarshal([]byte(docs(1, "STUDENT", "POST", path, `{"request_type_code":"OFFICIAL_TRANSCRIPT","purpose":"application"}`, 201)), &req); err != nil {
		t.Fatal(err)
	}
	review := func(body string, want int) string {
		return docs(5, "AFFAIRS_STAFF", "PATCH", path+"/"+req.ID, body, want)
	}
	review(`{"status":"UNDER_REVIEW","version":1,"pickup_date":"2026-12-26"}`, 400)
	review(`{"status":"UNDER_REVIEW","version":1}`, 200)
	review(`{"status":"APPROVED","version":2,"reason":"ok","pickup_date":"2026-02-30"}`, 400)
	review(`{"status":"APPROVED","version":2,"reason":"ok","pickup_date":"2026-12-26"}`, 200)
	if !strings.Contains(docs(1, "STUDENT", "GET", path+"/"+req.ID, "", 200), "2026-12-26") {
		t.Fatal("lost pickup")
	}
	grades := domainRequest(t, ctx, dsn, "grades")
	body := grades(1, "STUDENT", "GET", "/api/grades/mine", "", 200)
	if !strings.Contains(body, `"publication_status":"FINALIZED"`) {
		t.Fatal(body)
	}
}
