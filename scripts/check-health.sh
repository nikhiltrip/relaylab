#!/bin/sh
# This isolated Compose project owns its own network and temporary data volume.
set -eu
export COMPOSE_PROJECT_NAME="relaylab-check-$$"
export RELAYLAB_PORT=0
trap 'docker compose down --volumes --rmi local --timeout 5' EXIT

docker compose up -d --build --wait
base="http://$(docker compose port api 8080)"

expect() {
    path=$1
    expected=$2
    for attempt in $(seq 1 25); do
        status=$(curl --silent --max-time 3 -o /dev/null -w '%{http_code}' "$base/$path") || status=unreachable
        if [ "$status" = "$expected" ]; then
            echo "GET /$path -> $status"
            return
        fi
        sleep 0.3
    done
    echo "GET /$path expected $expected, got $status" >&2
    docker compose logs api >&2
    exit 1
}

expect livez 200
expect readyz 200
api_id=$(docker compose ps -q api)
docker compose stop db
expect livez 200
expect readyz 503
docker compose start db
expect readyz 200
test "$(docker compose ps -q api)" = "$api_id"
test "$(docker inspect --format '{{.RestartCount}}' "$api_id")" = 0
docker compose stop api
test "$(docker inspect --format '{{.State.ExitCode}}' "$api_id")" = 0
