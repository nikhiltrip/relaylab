#!/bin/sh
# This isolated Compose project owns its own network and temporary data volume.
set -eu
export COMPOSE_PROJECT_NAME="relaylab-check-$$"
export RELAYLAB_PORT=0
trap 'docker compose down --volumes --rmi local --timeout 5' EXIT

docker compose up -d --wait db
sh scripts/migrate-local.sh
sh scripts/migrate-local.sh
docker compose up -d --build --wait api
base="http://$(docker compose port api 8080)"

expect() {
    probe=$1
    expected=$2
    for attempt in $(seq 1 25); do
        status=$(curl --silent --max-time 3 -o /dev/null -w '%{http_code}' "$base/$probe") || status=unreachable
        if [ "$status" = "$expected" ]; then
            echo "GET /$probe -> $status"
            return
        fi
        sleep 0.3
    done
    echo "GET /$probe expected $expected, got $status" >&2
    docker compose logs api >&2
    exit 1
}

expect livez 200
expect readyz 200
docker run --rm --network "${COMPOSE_PROJECT_NAME}_default" \
    -v "$PWD/tests:/src/tests:ro" -w /src golang:1.26-bookworm \
    go test -tags integration -v /src/tests/integration/intake_test.go
sql() {
    docker compose exec -T db psql -XAt -v ON_ERROR_STOP=1 -U relaylab -d relaylab -c "$1"
}
test "$(sql 'SELECT count(*) FROM deliveries')" = 2
id=$(sql "SELECT id FROM deliveries WHERE tenant_id='10000000-0000-4000-8000-000000000001'")
path=v1/tenants/10000000-0000-4000-8000-000000000001/deliveries
docker compose restart api
# Docker can choose a different published port when the API restarts.
base="http://$(docker compose port api 8080)"
expect "$path/$id" 200
api_id=$(docker compose ps -q api)
restarts=$(docker inspect --format '{{.RestartCount}}' "$api_id")
docker compose stop db
expect livez 200
expect readyz 503
status=$(curl -sS --max-time 6 -o /dev/null -w '%{http_code}' "$base/$path" \
    -H 'Content-Type: application/json' -H 'Idempotency-Key: offline' \
    -d '{"destination_id":"20000000-0000-4000-8000-000000000001","payload":{}}')
test "$status" = 503
docker compose start db
expect readyz 200
test "$(docker compose ps -q api)" = "$api_id"
test "$(docker inspect --format '{{.RestartCount}}' "$api_id")" = "$restarts"
expect "$path/$id" 200
bash scripts/check-drain.sh "$api_id" "${base##*:}" "$path"
test "$(sql "SELECT count(*) FROM deliveries WHERE idempotency_key='drain'")" = 1
