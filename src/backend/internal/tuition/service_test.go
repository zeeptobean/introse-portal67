package tuition

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAddChargeDescriptionValidation(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()

	tests := []struct {
		name        string
		description string
		wantMessage string
	}{
		{
			name:        "empty description",
			description: "",
			wantMessage: "description is required",
		},
		{
			name:        "whitespace only description",
			description: "   \t\n  ",
			wantMessage: "description is required",
		},
		{
			name:        "ascii over 200 characters",
			description: strings.Repeat("a", 201),
			wantMessage: "description must be at most 200 characters",
		},
		{
			name:        "multibyte utf8 over 200 runes",
			description: strings.Repeat("đ", 201),
			wantMessage: "description must be at most 200 characters",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.AddCharge(ctx, 1, ChargeInput{
				StudentID:   1,
				TermID:      1,
				Description: tc.description,
				AmountVND:   100000,
			})
			if err == nil {
				t.Fatalf("expected validation error %q, got nil", tc.wantMessage)
			}
			var valErr *ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected *ValidationError, got %T: %v", err, err)
			}
			if valErr.Message != tc.wantMessage {
				t.Fatalf("got message %q, want %q", valErr.Message, tc.wantMessage)
			}
		})
	}
}

func TestTotalsStatus(t *testing.T) {
	tests := []struct {
		name        string
		charged     int64
		paid        int64
		wantBalance int64
		wantStatus  BalanceStatus
	}{
		{"no charges", 0, 0, 0, BalanceNoCharges},
		{"unpaid", 500000, 0, 500000, BalanceUnpaid},
		{"partial", 500000, 200000, 300000, BalancePartial},
		{"paid", 500000, 500000, 0, BalancePaid},
		{"credit balance", 6000000, 6500000, -500000, BalanceCredit},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := totals(tc.charged, tc.paid)
			if got.BalanceVND != tc.wantBalance || got.Status != tc.wantStatus {
				t.Fatalf(
					"totals(%d, %d) = {balance:%d status:%s}, want {balance:%d status:%s}",
					tc.charged, tc.paid, got.BalanceVND, got.Status, tc.wantBalance, tc.wantStatus,
				)
			}
		})
	}
}
