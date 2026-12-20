package tuition

import (
	"testing"
	"time"
)

func TestTuitionBalanceStates(t *testing.T) {
	for _, tc := range []Totals{
		{ChargedVND: 0, PaidVND: 0, BalanceVND: 0, Status: BalanceNoCharges},
		{ChargedVND: 100, PaidVND: 0, BalanceVND: 100, Status: BalanceUnpaid},
		{ChargedVND: 100, PaidVND: 99, BalanceVND: 1, Status: BalancePartial},
		{ChargedVND: 100, PaidVND: 100, BalanceVND: 0, Status: BalancePaid},
		{ChargedVND: 100, PaidVND: 101, BalanceVND: -1, Status: BalanceCredit},
	} {
		t.Run(string(tc.Status), func(t *testing.T) {
			if got := totals(tc.ChargedVND, tc.PaidVND); got != tc {
				t.Errorf("got %+v, want %+v", got, tc)
			}
		})
	}
}

func TestTuitionAmountBounds(t *testing.T) {
	for _, tc := range []struct {
		amount int64
		valid  bool
	}{
		{-1, false}, {0, false}, {1, true}, {1_000_000_000, true}, {1_000_000_001, false},
	} {
		if err := validateAmount(tc.amount); (err == nil) != tc.valid {
			t.Errorf("amount %d: valid = %t, error = %v", tc.amount, tc.valid, err)
		}
	}
}

func TestPaymentClockTolerance(t *testing.T) {
	for _, delta := range []time.Duration{-time.Minute, 0, time.Minute, 2 * time.Minute} {
		at := time.Now().Add(delta)
		if err := validatePaidAt(&at); (err != nil) != (delta > time.Minute) {
			t.Errorf("paid_at offset %v: unexpected validation result %v", delta, err)
		}
	}
}
