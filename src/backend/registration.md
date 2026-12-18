# Registration seat recovery

An add returns HTTP 202 with an `operation_id` and a `Location` header.
Poll that URL for the committed enrollment or rejection. Reuse the same
idempotency key for retries of the same student and section.

A drop commits the cancellation, its event and a pending seat-release
marker in PostgreSQL. The API tries the release once after commit. The
registration worker retries remaining markers. Each retry holds the same
section lock as add/drop and refreshes the committed holders from PostgreSQL.
Lua merges that snapshot with current Redis claims. A replay of an older
add can settle only the pending holder with its own operation ID.

The catalog's availability includes pending claims. PostgreSQL still checks
capacity when it writes the enrollment. The worker also refreshes open
sections every 30 seconds to repair stale Redis counts and holders.

## Upgrade and recover

- Stop old registration writers before switching to this version. Keep the
  Redis volume. On startup the service indexes unprocessed legacy stream
  commands and refreshes committed seats before accepting requests.
- An accepted operation with neither a claim hash nor a PostgreSQL receipt
  remains in the consumer group's pending list. Investigate the message and
  restore its claim from Redis persistence before replay. A known durable
  receipt allows the worker to reconcile and acknowledge a replay.
- Redis persists its stream and pending claims with AOF. The Compose
  configuration flushes every second. Whole-volume loss or abrupt loss
  before that flush can lose accepted claims that have no PostgreSQL receipt.
  After a database point-in-time restore, restore its matching Redis state
  or rebuild from the recovered database after resolving pending commands.
