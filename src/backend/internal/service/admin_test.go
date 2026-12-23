package service

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/app"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
)

func TestAdminOperations(t *testing.T) {
	ctx, db, dsn := serviceTestDB(t)
	sign, verify := authntest.Keys(t)
	pool := domainPool(t, ctx, dsn, "identity")
	api, err := app.NewIdentityHandler(pool, nil, sign, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	grades := app.NewDomainHandler("grades", domainPool(t, ctx, dsn, "grades"), verify, nil)
	call := func(token, method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		h := api
		if strings.HasPrefix(path, "/api/grades/") {
			h = grades
		}
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}
	login := func(id, pw string) auth.TokenPair {
		t.Helper()
		var pair auth.TokenPair
		result := call("", "POST", "/api/auth/login", fmt.Sprintf(`{"identifier":%q,"password":%q}`, id, pw), 200)
		if err := json.Unmarshal([]byte(result), &pair); err != nil || pair.AccessToken == "" {
			t.Fatal("login failed", err)
		}
		return pair
	}
	admin := login("QT0001", "portal67").AccessToken
	student := login("24120001", "portal67")
	const personalPath = "/api/auth/me/profile"
	const update = `{"version":0,"fields":{"phone":"0900000000"},"custom":[],"hidden":[],"photo":""}`
	call(student.AccessToken, "PUT", personalPath, update, 200)
	call(student.AccessToken, "PUT", personalPath, update, 409)
	call(student.AccessToken, "PUT", personalPath, `{"version":1,"fields":{"full_name":"Invalid"},"custom":[],"hidden":[],"photo":""}`, 400)
	if !strings.Contains(call(student.AccessToken, "GET", personalPath, "", 200), "0900000000") || strings.Contains(call(admin, "GET", personalPath, "", 200), "0900000000") {
		t.Fatal("profile was not scoped to the signed-in user")
	}
	const accounts = "/api/admin/accounts"
	const mine = "/api/grades/mine"
	call(student.AccessToken, "GET", accounts, "", 403)
	call(student.AccessToken, "GET", mine, "", 200)
	const deny = `{"role":"STUDENT","service":"grades","operation":"read","restricted":true}`
	// Administrative changes must fail closed if their audit insert fails.
	if _, err := db.Exec(ctx, "ALTER TABLE portal67_security.audit ADD CONSTRAINT fail_policy_audit CHECK (action <> 'policy.updated')"); err != nil {
		t.Fatal(err)
	}
	call(admin, "PUT", "/api/admin/policies", deny, 500)
	call(student.AccessToken, "GET", mine, "", 200)
	if _, err := db.Exec(ctx, "ALTER TABLE portal67_security.audit DROP CONSTRAINT fail_policy_audit"); err != nil {
		t.Fatal(err)
	}
	call(admin, "PUT", "/api/admin/policies", deny, 200)
	call(student.AccessToken, "GET", mine, "", 403)
	call(student.AccessToken, "GET", "/api/grades/me/results", "", 403)
	if !strings.Contains(call(admin, "GET", "/api/admin/policies", "", 200), "grades") {
		t.Fatal("missing restriction")
	}
	call(admin, "PUT", "/api/admin/policies", strings.Replace(deny, "true", "false", 1), 200)
	call(student.AccessToken, "GET", mine, "", 200)
	call(admin, "PUT", "/api/admin/policies", strings.Replace(deny, "STUDENT", "SYSTEM_ADMIN", 1), 400)
	call(admin, "PUT", "/api/admin/security", "{}", 400)
	call(admin, "PUT", "/api/admin/security", `{"min_password_length":13,"require_digit":true,"identifier_limit":5,"ip_limit":30}`, 200)
	if !strings.Contains(call(admin, "GET", "/api/admin/security", "", 200), `"require_digit":true`) {
		t.Fatal("lost settings")
	}
	const create = `{"institutional_id":"PA9999","email":"test@example.com","full_name":"Test","date_of_birth":"2001-01-01","role":"LECTURER","password":"longpassword1"}`
	call(admin, "POST", accounts, strings.Replace(create, "1\"}", "x\"}", 1), 400)
	call(admin, "POST", accounts, create, 201)
	call(admin, "POST", accounts, create, 409)
	lecturer := login(" TEST@example.com ", "longpassword1")
	call(lecturer.AccessToken, "GET", "/api/admin/audit", "", 403)
	call(lecturer.AccessToken, "PUT", "/api/admin/security", "{}", 403)
	lookup := func(q string) (string, int64) {
		t.Helper()
		body := call(admin, "GET", accounts+"?q="+q, "", 200)
		var users []struct {
			ID      string
			Version int64
		}
		if err := json.Unmarshal([]byte(body), &users); err != nil || len(users) != 1 || strings.Contains(body, "password") {
			t.Fatal("account lookup failed", err)
		}
		return accounts + "/" + users[0].ID, users[0].Version
	}
	path, v := lookup("24120001")
	reset := fmt.Sprintf(`{"password":"newpassword123","version":%d}`, v)
	call(admin, "PUT", path+"/password", reset, 200)
	call(admin, "PUT", path+"/password", reset, 409)
	call(student.AccessToken, "GET", mine, "", 401)
	call("", "POST", "/api/auth/refresh", fmt.Sprintf(`{"refresh_token":%q}`, student.RefreshToken), 401)
	current := login("24120001", "newpassword123")
	call(current.AccessToken, "GET", mine, "", 200)
	call(admin, "DELETE", path+"/sessions", "", 200)
	call(current.AccessToken, "GET", mine, "", 401)
	const profile = `{"full_name":"Test","email":"new@example.com","role":"AFFAIRS_STAFF","is_active":false,"version":%d}`
	path, v = lookup("PA9999")
	call(admin, "PUT", path, fmt.Sprintf(profile, v), 200)
	call(lecturer.AccessToken, "GET", "/api/auth/me", "", 401)
	inactive := call("", "POST", "/api/auth/login", `{"identifier":"PA9999","password":"longpassword1"}`, 403)
	call(admin, "PUT", "/api/admin/security", `{"min_password_length":13,"require_digit":true,"identifier_limit":1,"ip_limit":30}`, 200)
	wrong := call("", "POST", "/api/auth/login", `{"identifier":"student1@portal67.test","password":"wrong"}`, 401)
	if inactive != wrong || strings.Contains(inactive, "inactive") {
		t.Fatalf("login failure messages differ or disclose status: %s / %s", inactive, wrong)
	}
	call("", "POST", "/api/auth/login", `{"identifier":"24120001","password":"newpassword123"}`, 429)
	path, v = lookup("QT0001")
	call(admin, "PUT", path, fmt.Sprintf(profile, v), 403)
	log := call(admin, "GET", "/api/admin/audit?actor_id=1&action=access.denied", "", 200)
	if !strings.Contains(log, "192.0.2.1") || !strings.Contains(log, "grades/mine") {
		t.Fatal(log)
	}
	log = call(admin, "GET", "/api/admin/audit", "", 200)
	if strings.Contains(log, "newpassword123") || strings.Contains(log, student.AccessToken) || !strings.Contains(log, "credentials.reset") {
		t.Fatal("invalid audit trail")
	}
	if _, err := pool.Exec(ctx, "DELETE FROM portal67_security.audit"); err == nil {
		t.Fatal("audit log deletable")
	}
}
