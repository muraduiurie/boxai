#!/usr/bin/env bash
# Starts local dependencies, applies migrations, then runs the API, the web app
# and the public landing site together. Ctrl-C stops both; containers keep running (use `make down`).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  cp .env.example .env
  echo "created .env from .env.example"
fi
set -a; . ./.env; set +a

docker compose up -d --wait postgres minio
docker compose up minio-init
go run ./cmd/migrate

if [ ! -d node_modules ]; then
  npm install
fi

pids=()
cleanup() { kill "${pids[@]}" 2>/dev/null || true; wait 2>/dev/null || true; }
trap cleanup EXIT INT TERM

go run ./cmd/api & pids+=($!)
npm run dev --workspace @sparmetric/web & pids+=($!)
npm run dev --workspace @sparmetric/site & pids+=($!)
wait
