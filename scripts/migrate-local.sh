#!/bin/sh
# Use the database inside this Compose project. Never accept an external DATABASE_URL.
set -eu
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U relaylab -d relaylab -f /migrations/local.sql
