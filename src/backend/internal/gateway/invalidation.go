package gateway

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
)

func userVersionKey(prefix string, id int64) string {
	if prefix == "" {
		prefix = "p67"
	}
	return fmt.Sprintf("%s:sess-user-version:%d", prefix, id)
}

// versionCurrent reports whether a token issued at the given user version is
// as new as the latest directory event of the user.
func (g *Gateway) versionCurrent(ctx context.Context, userID, version int64) (bool, error) {
	latest, err := g.cache.Get(ctx, userVersionKey(g.prefix, userID)).Int64()
	if errors.Is(err, redis.Nil) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return latest <= version, nil
}

var advanceUserVersion = redis.NewScript(`
local current = redis.call('GET', KEYS[1])
if not current or tonumber(current) < tonumber(ARGV[1]) then
  redis.call('SET', KEYS[1], ARGV[1])
end
return 1
`)

// InvalidateCachedUsers advances a Redis version for each directory event.
// The update is idempotent, including if the gateway stops before acking.
func InvalidateCachedUsers(client *redis.Client, prefix string) func(context.Context, events.Event) error {
	return func(ctx context.Context, event events.Event) error {
		if event.Type != "identity.user.upserted" && event.Type != "identity.user.deactivated" {
			return nil
		}
		id, err := strconv.ParseInt(event.Aggregate.ID, 10, 64)
		if err != nil || id <= 0 || event.Aggregate.Version <= 0 || event.SchemaVersion != 1 {
			return errors.New("invalid directory event version")
		}
		return advanceUserVersion.Run(ctx, client, []string{userVersionKey(prefix, id)}, event.Aggregate.Version).Err()
	}
}
