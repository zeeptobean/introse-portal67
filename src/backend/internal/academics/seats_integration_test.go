package academics

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func redisSeatsForTest(t *testing.T, ctx context.Context) (*RedisSeats, *redis.Client, string) {
	t.Helper()
	redisURL := os.Getenv("PORTAL67_TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("set PORTAL67_TEST_REDIS_URL to test the Redis seat engine")
	}
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal("invalid test Redis URL")
	}
	client := redis.NewClient(options)
	prefix := "p67:test:" + uuid.NewString()
	t.Cleanup(func() {
		cleanup := context.Background()
		keys, _ := client.Keys(cleanup, prefix+":*").Result()
		if len(keys) > 0 {
			if err := client.Del(cleanup, keys...).Err(); err != nil {
				t.Errorf("remove test keys: %v", err)
			}
		}
		_ = client.Close()
	})
	seats := NewRedisSeats(client, prefix)
	if err := seats.Init(ctx); err != nil {
		t.Fatal(err)
	}
	return seats, client, prefix
}

// TestRedisSeatEngine covers ADR-007: atomic claims in Lua (TC-14, TC-15),
// 202-style pending operations, write-behind persistence, compensation of
// a refused claim, and release after a drop commits (BR-08).
func TestRedisSeatEngine(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	seats, client, prefix := redisSeatsForTest(t, ctx)
	const students = 50
	sectionID, studentIDs := seedRegistrationSection(t, ctx, pool, students)
	svc := NewService(NewStore(pool)).WithSeats(seats)
	if err := svc.LoadSeats(ctx); err != nil {
		t.Fatal(err)
	}
	taken := func() int {
		t.Helper()
		n, err := client.HGet(ctx, prefix+":seat:"+strconv.FormatInt(sectionID, 10), "taken").Int()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	active := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM enrollments WHERE section_id = $1 AND status = 'enrolled'", sectionID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	writeNext := func() {
		t.Helper()
		if err := svc.WriteNextSeat(ctx, "test-writer"); err != nil {
			t.Fatal(err)
		}
	}

	// TC-15: 50 students race for the last seat; the Lua claim admits one.
	type result struct {
		student int64
		op      Operation
		err     error
	}
	results := make(chan result, students)
	start := make(chan struct{})
	for _, id := range studentIDs {
		go func() {
			<-start
			op, err := svc.Register(ctx, id, sectionID, "race")
			results <- result{id, op, err}
		}()
	}
	close(start)
	var winner result
	var full int
	for range students {
		r := <-results
		switch {
		case r.err == nil:
			winner = r
		case errors.Is(r.err, ErrSectionFull):
			full++
		default:
			t.Fatalf("unexpected registration error: %v", r.err)
		}
	}
	if winner.op.ID == "" || full != students-1 || winner.op.Status != OperationPending {
		t.Fatalf("race: winner %+v, %d full; want one PENDING claim and %d full", winner.op, full, students-1)
	}
	if taken() != 1 || active() != 0 {
		t.Fatalf("before the worker: taken = %d, active = %d; want 1 and 0", taken(), active())
	}
	if op, err := svc.Operation(ctx, winner.student, winner.op.ID); err != nil || op.Status != OperationPending {
		t.Fatalf("pending operation = %+v, %v", op, err)
	}
	if _, err := svc.Operation(ctx, studentIDs[0]+studentIDs[1]-winner.student, winner.op.ID); !errors.Is(err, ErrOperationNotFound) {
		t.Fatalf("another student's operation error = %v, want ErrOperationNotFound", err)
	}
	if again, err := svc.Register(ctx, winner.student, sectionID, "race"); err != nil || again.ID != winner.op.ID {
		t.Fatalf("repeated key = %+v, %v; want operation %s", again, err, winner.op.ID)
	}

	// The worker persists the claim and settles it.
	writeNext()
	committed, err := svc.Operation(ctx, winner.student, winner.op.ID)
	if err != nil || committed.Status != OperationCommitted || committed.Enrollment == nil || committed.SettledAt == nil {
		t.Fatalf("settled operation = %+v, %v; want COMMITTED with its enrollment", committed, err)
	}
	if active() != 1 || taken() != 1 {
		t.Fatalf("after the worker: taken = %d, active = %d; want 1 and 1", taken(), active())
	}
	// TC-14: the full section refuses another student in Lua.
	other := studentIDs[0]
	if other == winner.student {
		other = studentIDs[1]
	}
	if _, err := svc.Register(ctx, other, sectionID, "after-full"); !errors.Is(err, ErrSectionFull) {
		t.Fatalf("full section error = %v, want ErrSectionFull", err)
	}
	// TC-13: a student cannot take the same section twice.
	if _, err := svc.Register(ctx, winner.student, sectionID, "twice"); !errors.Is(err, ErrAlreadyEnrolled) {
		t.Fatalf("second registration error = %v, want ErrAlreadyEnrolled", err)
	}

	// BR-08: the drop commits first, then the seat returns.
	if _, err := svc.Drop(ctx, winner.student, sectionID); err != nil {
		t.Fatal(err)
	}
	if taken() != 0 || active() != 0 {
		t.Fatalf("after the drop: taken = %d, active = %d; want 0 and 0", taken(), active())
	}

	// A claim the worker refuses is recorded as REJECTED and its seat is
	// given back exactly once, even when the worker settles it again.
	claim, err := svc.Register(ctx, other, sectionID, "refused")
	if err != nil || claim.Status != OperationPending || taken() != 1 {
		t.Fatalf("claim = %+v, %v, taken = %d", claim, err, taken())
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET is_active = false WHERE id = $1", other); err != nil {
		t.Fatal(err)
	}
	writeNext()
	rejected, err := svc.Operation(ctx, other, claim.ID)
	if err != nil || rejected.Status != OperationRejected || rejected.ErrorCode == nil || *rejected.ErrorCode != "NOT_ELIGIBLE" {
		t.Fatalf("refused operation = %+v, %v; want REJECTED NOT_ELIGIBLE", rejected, err)
	}
	if err := svc.settle(ctx, claim.ID); err != nil {
		t.Fatal(err)
	}
	if taken() != 0 || active() != 0 {
		t.Fatalf("after the refusal: taken = %d, active = %d; want 0 and 0", taken(), active())
	}
	var receipts int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM operations WHERE id = $1 AND status = 'REJECTED'", claim.ID).Scan(&receipts); err != nil || receipts != 1 {
		t.Fatalf("rejection receipts = %d, %v; want 1", receipts, err)
	}
	// The settled key keeps answering with its operation.
	if again, err := svc.Register(ctx, other, sectionID, "refused"); err != nil || again.ID != claim.ID || again.Status != OperationRejected {
		t.Fatalf("repeated refused key = %+v, %v", again, err)
	}
}

// TestSeatsLoadOnce checks reconcile_seats: loading reads PostgreSQL only
// for sections the engine does not hold yet.
func TestSeatsLoadOnce(t *testing.T) {
	ctx, pool := registrationTestDB(t)
	seats, client, prefix := redisSeatsForTest(t, ctx)
	sectionID, studentIDs := seedRegistrationSection(t, ctx, pool, 2)
	if _, err := NewService(NewStore(pool)).Register(ctx, studentIDs[0], sectionID, "direct"); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewStore(pool)).WithSeats(seats)
	if err := svc.LoadSeats(ctx); err != nil {
		t.Fatal(err)
	}
	key := prefix + ":seat:" + strconv.FormatInt(sectionID, 10)
	if n, err := client.HGet(ctx, key, "taken").Int(); err != nil || n != 1 {
		t.Fatalf("loaded taken = %d, %v; want 1", n, err)
	}
	if member, err := client.SIsMember(ctx, key+":holders", studentIDs[0]).Result(); err != nil || !member {
		t.Fatalf("holder loaded = %v, %v", member, err)
	}
	if err := client.HSet(ctx, key, "taken", 0).Err(); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadSeats(ctx); err != nil {
		t.Fatal(err)
	}
	if n, _ := client.HGet(ctx, key, "taken").Int(); n != 0 {
		t.Fatalf("a second load overwrote live seats: taken = %d", n)
	}
}
