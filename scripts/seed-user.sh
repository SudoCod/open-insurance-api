#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

# shellcheck disable=SC1091
source "${ROOT_DIR}/scripts/lib/compose.sh"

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

# When the stack uses host networking (or postgres has no bridge DNS name),
# connect via localhost. Bridge mode with port publishing also works on localhost.
resolve_postgres_host() {
  if docker ps --format '{{.Names}}' | grep -qx 'oi-postgres'; then
    local mode
    mode="$(docker inspect oi-postgres --format '{{.HostConfig.NetworkMode}}')"
    if [[ "${mode}" == "host" ]] || [[ "$(resolve_host_network)" == "1" ]]; then
      echo "127.0.0.1"
      return
    fi
    echo "postgres"
    return
  fi
  echo "localhost"
}

POSTGRES_HOST="$(resolve_postgres_host)"
echo "==> Seeding user (POSTGRES_HOST=${POSTGRES_HOST})"

run_seed() {
  POSTGRES_HOST="${POSTGRES_HOST}" \
    go run ./cmd/seed-user --email "$EMAIL" --password "$PASSWORD"
}

if [[ "${POSTGRES_HOST}" == "postgres" ]]; then
  network="$(docker inspect oi-postgres --format '{{range $name, $_ := .NetworkSettings.Networks}}{{$name}}{{end}}')"
  if [[ -z "${network}" ]]; then
    echo "postgres container has no compose network; falling back to 127.0.0.1" >&2
    POSTGRES_HOST="127.0.0.1"
    run_seed
  else
    docker run --rm \
      --network "${network}" \
      -e POSTGRES_HOST=postgres \
      -v "${ROOT_DIR}:/app" -w /app \
      golang:1.26-alpine \
      go run ./cmd/seed-user --email "$EMAIL" --password "$PASSWORD"
  fi
else
  run_seed
fi
