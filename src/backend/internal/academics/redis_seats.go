package academics

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	//go:embed lua/seat_reserve.lua
	seatReserveSource string
	//go:embed lua/seat_release.lua
	seatReleaseSource string
	//go:embed lua/seat_load.lua
	seatLoadSource string

	seatReserve = redis.NewScript(seatReserveSource)
	seatRelease = redis.NewScript(seatReleaseSource)
	seatLoad    = redis.NewScript(seatLoadSource)
)

const (
	seatWriterGroup = "registration-writer"
	// settledTTL keeps a settled claim readable while clients poll it; the
	// operations table keeps the durable receipt.
	settledTTL = 24 * time.Hour
	// reclaimAfter hands a claim whose worker stopped to another worker.
	reclaimAfter = 10 * time.Second
)

// RedisSeats is the Redis Lua adapter of SeatEngine (RedisSeatEngine in PA3).
type RedisSeats struct {
	client *redis.Client
	prefix string
}

func NewRedisSeats(client *redis.Client, prefix string) *RedisSeats {
	return &RedisSeats{client: client, prefix: prefix}
}

func (r *RedisSeats) seatKey(sectionID int64) string {
	return fmt.Sprintf("%s:seat:%d", r.prefix, sectionID)
}

func (r *RedisSeats) holdersKey(sectionID int64) string { return r.seatKey(sectionID) + ":holders" }
func (r *RedisSeats) operationKey(id string) string     { return r.prefix + ":seat-op:" + id }
func (r *RedisSeats) streamKey() string                 { return r.prefix + ":seat-commands" }

func (r *RedisSeats) idempotencyKey(studentID int64, key string) string {
	return fmt.Sprintf("%s:seat-idem:%d:%s", r.prefix, studentID, key)
}

// Init creates the command stream and its consumer group.
func (r *RedisSeats) Init(ctx context.Context) error {
	err := r.client.XGroupCreateMkStream(ctx, r.streamKey(), seatWriterGroup, "0").Err()
	if err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP ") {
		return err
	}
	return nil
}

func (r *RedisSeats) Reserve(ctx context.Context, c Claim) (ReserveOutcome, string, error) {
	keys := []string{r.seatKey(c.SectionID), r.holdersKey(c.SectionID), r.operationKey(c.OperationID),
		r.idempotencyKey(c.StudentID, c.IdempotencyKey), r.streamKey()}
	reply, err := seatReserve.Run(ctx, r.client, keys, c.Capacity, c.StudentID, c.SectionID, c.OperationID,
		c.AcceptedAt.UTC().Format(time.RFC3339Nano), c.IdempotencyKey, int(settledTTL.Seconds())).StringSlice()
	if err != nil {
		return "", "", fmt.Errorf("reserve seat: %w", err)
	}
	if len(reply) != 2 {
		return "", "", errors.New("reserve seat: unexpected reply")
	}
	return ReserveOutcome(reply[0]), reply[1], nil
}

func (r *RedisSeats) Release(ctx context.Context, sectionID, studentID int64, operationID string) error {
	keys := []string{r.seatKey(sectionID), r.holdersKey(sectionID), r.operationKey(operationID)}
	if err := seatRelease.Run(ctx, r.client, keys, studentID, int(settledTTL.Seconds())).Err(); err != nil {
		return fmt.Errorf("release seat: %w", err)
	}
	return nil
}

func (r *RedisSeats) Load(ctx context.Context, sectionID int64, taken int32, holders []int64) error {
	args := []any{taken}
	for _, id := range holders {
		args = append(args, id)
	}
	err := seatLoad.Run(ctx, r.client, []string{r.seatKey(sectionID), r.holdersKey(sectionID)}, args...).Err()
	if err != nil {
		return fmt.Errorf("load seats of section %d: %w", sectionID, err)
	}
	return nil
}

func (r *RedisSeats) Pending(ctx context.Context, operationID string) (PendingClaim, bool, error) {
	fields, err := r.client.HGetAll(ctx, r.operationKey(operationID)).Result()
	if err != nil {
		return PendingClaim{}, false, fmt.Errorf("read claim %s: %w", operationID, err)
	}
	if fields["status"] == "" {
		return PendingClaim{}, false, nil
	}
	c := PendingClaim{
		Claim:     Claim{OperationID: operationID, IdempotencyKey: fields["idempotency_key"]},
		Status:    OperationStatus(fields["status"]),
		ErrorCode: fields["error_code"],
	}
	c.StudentID, _ = strconv.ParseInt(fields["student"], 10, 64)
	c.SectionID, _ = strconv.ParseInt(fields["section"], 10, 64)
	c.EnrollmentID, _ = strconv.ParseInt(fields["enrollment_id"], 10, 64)
	if c.AcceptedAt, err = time.Parse(time.RFC3339Nano, fields["accepted_at"]); err != nil {
		return PendingClaim{}, false, fmt.Errorf("read claim %s: %w", operationID, err)
	}
	if raw := fields["settled_at"]; raw != "" {
		settled, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return PendingClaim{}, false, fmt.Errorf("read claim %s: %w", operationID, err)
		}
		c.SettledAt = &settled
	}
	return c, true, nil
}

func (r *RedisSeats) Settle(ctx context.Context, operationID string, status OperationStatus, errorCode string, enrollmentID int64) error {
	key := r.operationKey(operationID)
	_, err := r.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, key, "status", string(status), "error_code", errorCode,
			"enrollment_id", enrollmentID, "settled_at", time.Now().UTC().Format(time.RFC3339Nano))
		p.Expire(ctx, key, settledTTL)
		return nil
	})
	if err != nil {
		return fmt.Errorf("settle claim %s: %w", operationID, err)
	}
	return nil
}

// Next returns a claim another worker left unacknowledged for a while, or
// else waits up to a second for a new one.
func (r *RedisSeats) Next(ctx context.Context, worker string) (string, string, error) {
	messages, _, err := r.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: r.streamKey(), Group: seatWriterGroup, Consumer: worker, Start: "0", MinIdle: reclaimAfter, Count: 1,
	}).Result()
	if err != nil {
		return "", "", err
	}
	if len(messages) == 0 {
		streams, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group: seatWriterGroup, Consumer: worker, Streams: []string{r.streamKey(), ">"}, Count: 1, Block: time.Second,
		}).Result()
		if errors.Is(err, redis.Nil) {
			return "", "", nil
		}
		if err != nil {
			return "", "", err
		}
		if len(streams) == 0 || len(streams[0].Messages) == 0 {
			return "", "", nil
		}
		messages = streams[0].Messages
	}
	operationID, _ := messages[0].Values["operation"].(string)
	return messages[0].ID, operationID, nil
}

func (r *RedisSeats) Ack(ctx context.Context, messageID string) error {
	_, err := r.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.XAck(ctx, r.streamKey(), seatWriterGroup, messageID)
		p.XDel(ctx, r.streamKey(), messageID)
		return nil
	})
	return err
}
