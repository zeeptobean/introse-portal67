//go:build pa5

package service

import (
	"fmt"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
	"strings"
	"testing"
)

func TestPA5ChargeDescription(t *testing.T) {
	ctx, _, dsn := serviceTestDB(t)
	call := domainRequest(t, ctx, dsn, routing.Affairs)
	for _, n := range []int{200, 201} {
		status := 201
		if n > 200 {
			status = 400
		}
		call(5, "AFFAIRS_STAFF", "POST", "/api/affairs/staff/charges", fmt.Sprintf(`{"student_id":"1","term_id":"1","amount_vnd":1000,"description":"%s"}`, strings.Repeat("x", n)), status)
	}
}
