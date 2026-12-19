#!/usr/bin/env bash
set -euo pipefail

# Use a disposable stack. An explicit container name supports a backend
# running outside Compose with no published PostgreSQL or Redis port.
postgres() {
  if [[ -n "${PERF_POSTGRES_CONTAINER:-}" ]]; then
    docker exec -i "$PERF_POSTGRES_CONTAINER" psql -X -U "${PERF_POSTGRES_USER:-postgres}" -d "${PERF_POSTGRES_DATABASE:-postgres}" "$@"
  else
    docker compose exec -T db psql -X -U portal67 -d portal67 "$@"
  fi
}

redis() {
  if [[ -n "${PERF_REDIS_CONTAINER:-}" ]]; then
    docker exec -i "$PERF_REDIS_CONTAINER" redis-cli "$@"
  else
    docker compose exec -T redis-v2 redis-cli "$@"
  fi
}

root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root"
results=${PERF_RESULTS_DIR:-perf-results}
mkdir -p "$results"
run_id=${RACE_RUN:-$(date +%s)-$$}
k6_bin=${K6_BIN:-k6}
postgres -v run_id="$run_id" < tests/k6/registration-fixture.sql

for mode in last full writes; do
  section_id=
  for attempt in $(seq 1 30); do
    section_id=$(postgres -qtA -v ON_ERROR_STOP=1 -v run_id="$run_id" -v mode="$mode" <<'SQL'
INSERT INTO registration.registration_windows (term_id, program_track, cohort_year, opens_at, closes_at, drop_deadline, status)
SELECT id, 'STANDARD', 2024, registration_opens_at, registration_closes_at, registration_closes_at, 'OPEN'
FROM registration.terms WHERE code = 'PERF-' || :'run_id' ON CONFLICT DO NOTHING;
SELECT s.id FROM registration.sections s
JOIN registration.terms t ON t.id = s.term_id
JOIN registration.section_seats seats ON seats.section_id = s.id
WHERE t.code = 'PERF-' || :'run_id' AND s.section_code = :'mode'
    AND (SELECT count(*) FROM registration.users WHERE email LIKE 'perf-student-%@portal67.test') = 101;
SQL
)
    if [[ -n "$section_id" ]]; then break; fi
    sleep 1
  done
  test -n "$section_id"

  if [[ "$mode" == writes ]]; then
    previous_threshold=$(redis --raw CONFIG GET slowlog-log-slower-than | tail -n1)
    previous_length=$(redis --raw CONFIG GET slowlog-max-len | tail -n1)
    slowlog=$(mktemp)
    restore_slowlog() {
      rm -f -- "$slowlog"
      redis CONFIG SET slowlog-log-slower-than "$previous_threshold" >/dev/null
      redis CONFIG SET slowlog-max-len "$previous_length" >/dev/null
    }
    trap restore_slowlog EXIT
    # Redis also logs commands within scripts. Preserve early reservations
    # while 100 workers poll and the consumer rebuilds each holder set.
    capture_length=65536
    redis CONFIG SET slowlog-max-len "$capture_length" >/dev/null
    redis CONFIG SET slowlog-log-slower-than 0 >/dev/null
    redis SLOWLOG RESET >/dev/null
  fi

  "$k6_bin" run -e "RACE_RUN=$run_id" -e "RACE_CASE=$mode" -e "SECTION_ID=$section_id" \
    --summary-export "$results/registration-$mode.json" tests/k6/registration-race.js

  if [[ "$mode" == writes ]]; then
    redis --json SLOWLOG GET "$capture_length" > "$slowlog"
    python3 - "$results" "$slowlog" <<'PY'
import hashlib
import json
import pathlib
import sys

out = pathlib.Path(sys.argv[1])
source = pathlib.Path("src/backend/internal/academics/lua/seat_reserve.lua").read_bytes()
digest = hashlib.sha1(source).hexdigest()
entries = json.loads(pathlib.Path(sys.argv[2]).read_text())
durations = sorted(row[2] for row in entries
                   if len(row[3]) > 1 and (
                       (row[3][0].upper() == "EVALSHA" and row[3][1] == digest) or
                       (row[3][0].upper() == "EVAL" and row[3][1].startswith("-- seat_reserve.lua"))))
assert len(durations) >= 100, f"expected at least 100 Lua calls, found {len(durations)}"
summary = {"calls": len(durations), "max_us": max(durations), "p95_us": durations[(95 * len(durations) + 99) // 100 - 1]}
(out / "registration-lua.json").write_text(json.dumps(summary, indent=2) + "\n")
print(json.dumps(summary))
assert summary["max_us"] <= 10000, summary
PY
    restore_slowlog
    trap - EXIT
  fi

  expected=1
  if [[ "$mode" == writes ]]; then expected=100; fi
  result=$(postgres -tA -F ',' -v ON_ERROR_STOP=1 -v section_id="$section_id" -v run_id="$run_id" <<'SQL'
SELECT s.capacity, s.active_count,
    (SELECT count(*) FROM registration.enrollments e WHERE e.section_id = s.section_id AND e.status = 'enrolled'),
    (SELECT count(DISTINCT o.student_id) FROM registration.operations o
        WHERE o.section_id = s.section_id AND o.status = 'COMMITTED' AND o.action = 'ADD'
            AND left(o.idempotency_key, length('perf-' || :'run_id' || '-')) = 'perf-' || :'run_id' || '-')
FROM registration.section_seats s WHERE s.section_id = :section_id;
SQL
)
  expected_row="$expected,$expected,$expected,$expected"
  if [[ "$result" != "$expected_row" ]]; then
    echo "$mode database capacity, seat count, enrollment count and committed students: expected $expected_row, got $result" >&2
    exit 1
  fi
  printf '%s\n' "$result" > "$results/registration-$mode-db.csv"
  if [[ "$mode" == full ]]; then printf '%s\n' "$section_id" > "$results/registration-full-section.txt"; fi
done
