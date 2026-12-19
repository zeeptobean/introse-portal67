-- Finish publishing the Redis receipt after PostgreSQL and seats agree.
-- A delayed retry cannot shorten the lifetime of a different key owner.
-- KEYS: 1 operation hash, 2 idempotency key
-- ARGV: 1 operation ID, 2 status, 3 error code, 4 enrollment ID,
--       5 settled timestamp, 6 TTL in seconds
if redis.call('EXISTS', KEYS[1]) == 1 then
  redis.call('HSET', KEYS[1], 'status', ARGV[2], 'error_code', ARGV[3],
    'enrollment_id', ARGV[4], 'settled_at', ARGV[5])
  redis.call('EXPIRE', KEYS[1], ARGV[6])
end
if redis.call('GET', KEYS[2]) == ARGV[1] then
  redis.call('EXPIRE', KEYS[2], ARGV[6])
end
return 1
