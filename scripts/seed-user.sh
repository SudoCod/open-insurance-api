#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

EMAIL="${SEED_EMAIL:-user@example.com}"
PASSWORD="${SEED_PASSWORD:-secret123}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --email)
      EMAIL="$2"
      shift 2
      ;;
    --password)
      PASSWORD="$2"
      shift 2
      ;;
    *)
      echo "unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

run_seed() {
  go run ./cmd/seed-user --email "$EMAIL" --password "$PASSWORD"
}

if docker ps --format '{{.Names}}' | grep -qx 'oi-postgres'; then
  echo "==> Seeding user via Docker network (POSTGRES_HOST=postgres)"
  network="$(docker inspect oi-postgres --format '{{range $name, $_ := .NetworkSettings.Networks}}{{$name}}{{end}}')"
  docker run --rm \
    --network "$network" \
    -e POSTGRES_HOST=postgres \
    -v "${ROOT_DIR}:/app" -w /app \
    golang:1.26-alpine \
    go run ./cmd/seed-user --email "$EMAIL" --password "$PASSWORD"
else
  echo "==> Seeding user via localhost Postgres"
  run_seed
fi
