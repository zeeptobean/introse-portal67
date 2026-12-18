-- seat_release.lua (ADR-007): give back the seat an operation held, once.
-- KEYS: 1 seat counter hash, 2 holder set, 3 operation hash
-- ARGV: 1 student ID, 2 TTL in seconds of the operation hash
if redis.call('HGET', KEYS[3], 'released') == '1' then
  return 0
end
if redis.call('EXISTS', KEYS[1]) == 1 and tonumber(redis.call('HGET', KEYS[1], 'taken')) > 0 then
  redis.call('HINCRBY', KEYS[1], 'taken', -1)
end
redis.call('SREM', KEYS[2], ARGV[1])
redis.call('HSET', KEYS[3], 'released', '1')
redis.call('EXPIRE', KEYS[3], ARGV[2])
return 1
