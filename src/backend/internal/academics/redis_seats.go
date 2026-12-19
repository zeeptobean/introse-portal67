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
	//go:embed lua/seat_load.lua
	seatLoadSource string
	//go:embed lua/seat_settle.lua
	seatSettleSource string

	seatReserve = redis.NewScript(seatReserveSource)
	seatLoad    = redis.NewScript(seatLoadSource)
	seatSettle  = redis.NewScript(seatSettleSource)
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
func (r *RedisSeats) pendingKey(sectionID int64) string { return r.seatKey(sectionID) + ":pending" }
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
	return r.indexLegacyClaims(ctx)
}

// indexLegacyClaims upgrades outstanding commands from the set-only seat
// engine. Modern commands carry a section in the stream and are already
// indexed. Pause old registration instances before starting this version.
func (r *RedisSeats) indexLegacyClaims(ctx context.Context) error {
	for start := "-"; ; {
		batch, err := r.client.XRangeN(ctx, r.streamKey(), start, "+", 100).Result()
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		for _, msg := range batch {
			if _, current := msg.Values["section"]; current {
				continue
			}
			id, _ := msg.Values["operation"].(string)
			claim, ok, err := r.Pending(ctx, id)
			if err != nil {
				return err
			}
			if !ok {
				// Another writer may have finished and deleted it after XRANGE.
				current, err := r.client.XRangeN(ctx, r.streamKey(), msg.ID, msg.ID, 1).Result()
				if err != nil {
					return err
				}
				if len(current) != 0 {
					return fmt.Errorf("legacy seat command %s has no claim data", msg.ID)
				}
				continue
			}
			if claim.Status == OperationPending {
				// Check the claim again inside Lua so startup cannot resurrect
				// a command another new worker has settled in the meantime.
				err = redisIndexClaim.Run(ctx, r.client, []string{r.streamKey(), r.operationKey(id),
					r.pendingKey(claim.SectionID), r.idempotencyKey(claim.StudentID, claim.IdempotencyKey)},
					msg.ID, claim.StudentID, id).Err()
				if err != nil {
					return err
				}
			}
		}
		start = "(" + batch[len(batch)-1].ID
	}
}

var redisIndexClaim = redis.NewScript(`
	if #redis.call('XRANGE', KEYS[1], ARGV[1], ARGV[1], 'COUNT', 1) > 0
		and redis.call('HGET', KEYS[2], 'status') == 'PENDING'
		and redis.call('HGET', KEYS[2], 'reconciled') ~= '1' then
		redis.call('HSETNX', KEYS[3], ARGV[2], ARGV[3])
		redis.call('SET', KEYS[4], ARGV[3], 'NX')
		if redis.call('GET', KEYS[4]) == ARGV[3] then redis.call('PERSIST', KEYS[4]) end
		return 1
	end
	return 0
`)

func (r *RedisSeats) Reserve(ctx context.Context, c Claim) (ReserveOutcome, string, error) {
	keys := []string{r.seatKey(c.SectionID), r.holdersKey(c.SectionID), r.operationKey(c.OperationID),
		r.idempotencyKey(c.StudentID, c.IdempotencyKey), r.streamKey(), r.pendingKey(c.SectionID)}
	reply, err := seatReserve.Run(ctx, r.client, keys, c.Capacity, c.StudentID, c.SectionID, c.OperationID,
		c.AcceptedAt.UTC().Format(time.RFC3339Nano), c.IdempotencyKey).StringSlice()
	if err != nil {
		return "", "", fmt.Errorf("reserve seat: %w", err)
	}
	if len(reply) != 2 {
		return "", "", errors.New("reserve seat: unexpected reply")
	}
	return ReserveOutcome(reply[0]), reply[1], nil
}

func (r *RedisSeats) ByKey(ctx context.Context, studentID int64, key string) (string, error) {
	id, err := r.client.Get(ctx, r.idempotencyKey(studentID, key)).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return id, err
}

func (r *RedisSeats) Reconcile(ctx context.Context, sectionID, version int64, holders []int64, studentID int64, operationID string) error {
	args := make([]any, 0, len(holders)+3)
	args = append(args, version, studentID, operationID)
	for _, id := range holders {
		args = append(args, id)
	}
	keys := []string{r.seatKey(sectionID), r.holdersKey(sectionID), r.pendingKey(sectionID), r.operationKey(operationID)}
	applied, err := seatLoad.Run(ctx, r.client, keys, args...).Int()
	if err != nil {
		return fmt.Errorf("load seats of section %d: %w", sectionID, err)
	}
	if applied == 0 {
		return fmt.Errorf("load seats of section %d: a newer seat snapshot was applied", sectionID)
	}
	return nil
}

func (r *RedisSeats) Taken(ctx context.Context, sectionIDs []int64) (map[int64]int32, error) {
	cmds := make([]*redis.IntCmd, len(sectionIDs))
	_, err := r.client.Pipelined(ctx, func(p redis.Pipeliner) error {
		for i, id := range sectionIDs {
			cmds[i] = p.SCard(ctx, r.holdersKey(id))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int32, len(sectionIDs))
	for i, cmd := range cmds {
		counts[sectionIDs[i]] = int32(cmd.Val())
	}
	return counts, nil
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
	if c.StudentID <= 0 || c.SectionID <= 0 || c.IdempotencyKey == "" {
		return PendingClaim{}, false, fmt.Errorf("read claim %s: missing student, section or idempotency key", operationID)
	}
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

func (r *RedisSeats) Settle(ctx context.Context, claim Claim, status OperationStatus, errorCode string, enrollmentID int64) error {
	keys := []string{r.operationKey(claim.OperationID), r.idempotencyKey(claim.StudentID, claim.IdempotencyKey)}
	err := seatSettle.Run(ctx, r.client, keys, claim.OperationID, string(status), errorCode, enrollmentID,
		time.Now().UTC().Format(time.RFC3339Nano), int(settledTTL.Seconds())).Err()
	if err != nil {
		return fmt.Errorf("settle claim %s: %w", claim.OperationID, err)
	}
	return nil
}

// Next returns a claim another worker left unacknowledged for a while, or
// else waits up to a second for a new one.
func (r *RedisSeats) Next(ctx context.Context, worker string) (string, string, error) {
	messages, _, err := r.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: r.streamKey(), Group: seatWriterGroup, Consumer: worker, Start: "0", MinIdle: reclaimAfter, Count: 1,
	}).Result()
	if err != nil && strings.HasPrefix(err.Error(), "NOGROUP ") {
		return "", "", r.Init(ctx)
	}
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
