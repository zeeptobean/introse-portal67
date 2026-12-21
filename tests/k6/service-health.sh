#!/usr/bin/env bash
# Linux Compose runner can reach the bridge directly. Exclude Docker CLI
# startup time and keep all application ports private.
set -euo pipefail
owners=(gateway identity-service academic-service affairs-service notification-service registration-service grades-service)
for i in "${!owners[@]}"; do
  id=$(docker compose ps -q "${owners[i]}")
  ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$id")
  urls[i]="http://$ip:$((8080+i))/health"
done
start=$SECONDS
for sample in 0 1 2; do
  until ((SECONDS >= start+10*sample)); do sleep 0.1; done
  for i in "${!owners[@]}"; do
    response=$(curl --noproxy '*' -sS -o /dev/null --max-time 2 -w '%{http_code} %{time_total}' "${urls[i]}")
    echo "$sample ${owners[i]} $response"
    awk '$1!=200 || $2>0.050 {exit 1}' <<<"$response"
  done
done
