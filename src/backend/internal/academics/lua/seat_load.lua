-- Rebuild the holder set from the locked PostgreSQL snapshot and live
-- Redis claims. The optional settlement only removes its own claim.
-- KEYS: 1 seat counter hash, 2 holder set, 3 pending holder map, 4 operation
-- ARGV: 1 snapshot version, 2 settling student ID, 3 settling operation ID,
--       4.. committed student IDs
local previous = redis.call('HGET', KEYS[1], 'snapshot_version')
local version = ARGV[1]
-- Keep BIGINT precision and fence a delayed snapshot after a timeout.
if previous and (#version < #previous or (#version == #previous and version < previous)) then
  return 0
end
if ARGV[3] ~= '' and redis.call('HGET', KEYS[3], ARGV[2]) == ARGV[3] then
  redis.call('HDEL', KEYS[3], ARGV[2])
end
if ARGV[3] ~= '' and redis.call('EXISTS', KEYS[4]) == 1 then
  redis.call('HSET', KEYS[4], 'reconciled', '1')
end
redis.call('DEL', KEYS[2])
for i = 4, #ARGV do
  redis.call('SADD', KEYS[2], ARGV[i])
end
for _, student in ipairs(redis.call('HKEYS', KEYS[3])) do
  redis.call('SADD', KEYS[2], student)
end
redis.call('HSET', KEYS[1], 'taken', redis.call('SCARD', KEYS[2]), 'snapshot_version', version)
return 1
