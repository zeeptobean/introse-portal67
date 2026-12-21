#!/usr/bin/env bash
# Run only on the disposable Linux Compose stack. Require actual CPU throttling
# during the student probes so a quiet registration service cannot pass.
set -euo pipefail
id=$(docker compose ps -q registration-service)
previous=$(docker inspect -f '{{.HostConfig.NanoCpus}}' "$id")
restore() {
  docker update --cpus "$(awk -v nano="$previous" 'BEGIN {print nano/1e9}')" "$id" >/dev/null
}
docker update --cpus 0.5 "$id" >/dev/null
trap restore EXIT
stats() {
  docker exec "$id" cat /sys/fs/cgroup/cpu.stat
}
stats > perf-results/cpu-before.txt
k6 run -e SECTION_ID="$(cat perf-results/registration-full-section.txt)" \
  --summary-export=perf-results/fault-isolation.json tests/k6/fault-isolation.js &
load=$!
sleep 6
stats > perf-results/cpu-start.txt
sleep 10
stats > perf-results/cpu-end.txt
wait "$load"
awk 'NR==FNR { base[$1]=$2; next }
  { delta[$1]=$2-base[$1] }
  END {
    periods=delta["nr_periods"]; limited=delta["nr_throttled"]
    print limited, "throttled periods out of", periods
    if (periods < 90 || limited < periods*0.9) exit 1
  }' perf-results/cpu-{start,end}.txt
