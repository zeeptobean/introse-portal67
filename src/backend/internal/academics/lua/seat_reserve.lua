-- seat_reserve.lua (ADR-007): claim one seat in a section and record the
-- pending operation in one atomic step.
-- KEYS: 1 seat counter hash, 2 holder set, 3 operation hash,
--       4 idempotency key, 5 command stream
-- ARGV: 1 capacity, 2 student ID, 3 section ID, 4 operation ID,
--       5 accepted at (RFC 3339), 6 idempotency key, 7 key TTL in seconds
local earlier = redis.call('GET', KEYS[4])
if earlier then
  return {'EXISTING', earlier}
end
if redis.call('EXISTS', KEYS[1]) == 0 then
  return {'NOT_READY', ''}
end
if redis.call('SISMEMBER', KEYS[2], ARGV[2]) == 1 then
  return {'DUPLICATE_ENROLLMENT', ''}
end
local taken = tonumber(redis.call('HGET', KEYS[1], 'taken'))
if taken >= tonumber(ARGV[1]) then
  return {'CAPACITY_EXCEEDED', ''}
end
redis.call('HINCRBY', KEYS[1], 'taken', 1)
redis.call('SADD', KEYS[2], ARGV[2])
redis.call('HSET', KEYS[3], 'student', ARGV[2], 'section', ARGV[3], 'status', 'PENDING',
  'accepted_at', ARGV[5], 'idempotency_key', ARGV[6])
redis.call('SET', KEYS[4], ARGV[4], 'EX', ARGV[7])
redis.call('XADD', KEYS[5], '*', 'operation', ARGV[4])
return {'RESERVED', ARGV[4]}
