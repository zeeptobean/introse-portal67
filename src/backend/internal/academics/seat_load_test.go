//go:build performance

package academics

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestSeatThroughput measures distinct successful reservations through the
// production Redis adapter, independently of HTTP and the PostgreSQL writer.
// Run on disposable Redis only. Each test has an isolated key prefix.
func TestSeatThroughput(t *testing.T) {
	if os.Getenv("PORTAL67_TEST_REDIS_URL") == "" {
		t.Fatal("missing disposable Redis URL")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	seats, _, _ := redisSeatsForTest(t, ctx)
	if err := seats.Reconcile(ctx, 1, 1, nil, 0, ""); err != nil {
		t.Fatal(err)
	}
	const duration = 3 * time.Minute
	const rate = 550
	const total = rate * int(duration/time.Second)
	start := time.Now()
	for i := 1; i <= total; i++ {
		// Pace in small batches to avoid relying on sub-millisecond timer precision.
		if i%11 == 1 {
			time.Sleep(time.Until(start.Add(time.Duration(i-1) * time.Second / rate)))
		}
		id := uuid.NewString()
		outcome, returned, err := seats.Reserve(ctx, Claim{OperationID: id, StudentID: int64(i), SectionID: 1, Capacity: int32(total), IdempotencyKey: id, AcceptedAt: time.Now()})
		if err != nil || outcome != Reserved || returned != id {
			t.Fatalf("claim %d returned %s: %v", i, outcome, err)
		}
	}
	time.Sleep(time.Until(start.Add(duration)))
	elapsed := time.Since(start)
	achieved := float64(total) / elapsed.Seconds()
	t.Logf("%d reservations in %v, %.2f/s", total, elapsed, achieved)
	if achieved < 500 {
		t.Fatal("below NFR-03")
	}
}
