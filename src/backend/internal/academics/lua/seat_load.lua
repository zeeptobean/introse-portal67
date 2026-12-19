-- seat_load.lua (reconcile_seats, ADR-007): load a section's seats from
-- PostgreSQL. Seats already loaded are live and are left alone.
-- KEYS: 1 seat counter hash, 2 holder set
-- ARGV: 1 seats taken, 2.. student IDs holding a seat
if redis.call('EXISTS', KEYS[1]) == 1 then
  return 0
end
redis.call('DEL', KEYS[2])
for i = 2, #ARGV do
  redis.call('SADD', KEYS[2], ARGV[i])
end
redis.call('HSET', KEYS[1], 'taken', ARGV[1])
return 1
