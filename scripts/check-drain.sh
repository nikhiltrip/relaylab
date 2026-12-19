#!/usr/bin/env bash
# Hold an HTTP handler open until its server has received SIGTERM.
set -eu
api=$1
port=$2
path=$3
body='{"destination_id":"20000000-0000-4000-8000-000000000001","payload":{"report":99}}'

exec 3<>"/dev/tcp/127.0.0.1/$port"
printf 'POST /%s HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\n' "$path" >&3
printf 'Idempotency-Key: drain\r\nContent-Length: %s\r\nExpect: 100-continue\r\n\r\n' "${#body}" >&3
read -r -t 5 status <&3
[[ $status == *"100 Continue"* ]]
read -r -t 5 blank <&3

start=$SECONDS
before=$(docker logs "$api" 2>&1 | grep -c "draining HTTP requests" || true)
docker kill --signal=TERM "$api" >/dev/null
# Skip any shutdown logged during the earlier restart.
while [[ $(docker logs "$api" 2>&1 | grep -c 'draining HTTP requests' || true) -le $before ]]; do
    (( SECONDS - start < 4 )) || exit 1
    sleep 0.1
done
printf '%s' "$body" >&3
read -r -t 6 status <&3
echo "$status"
[[ $status == *"202 Accepted"* ]]
exec 3>&-
while [[ $(docker inspect --format '{{.State.Running}}' "$api") == true ]]; do
    (( SECONDS - start < 8 )) || exit 1
    sleep 0.1
done
test "$(docker inspect --format '{{.State.ExitCode}}' "$api")" = 0
