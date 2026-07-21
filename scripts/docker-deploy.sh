#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"
# shellcheck disable=SC1091
source "${ROOT_DIR}/scripts/lib/compose.sh"

echo "==> Deploying Open Insurance stack"
./scripts/docker-build.sh
./scripts/docker-up.sh all

gateway_ready() {
  curl -sf --connect-timeout 2 --max-time 5 \
    "http://127.0.0.1:${GATEWAY_PROXY_PORT:-8000}/identity/healthz" >/dev/null 2>&1 \
    || compose exec -T identity wget -qO- --timeout=3 "http://gateway:8000/identity/healthz" >/dev/null 2>&1
}

echo "==> Waiting for gateway health"
for i in {1..30}; do
  if gateway_ready; then
    echo "==> Gateway is reachable"
    exit 0
  fi
  printf "."
  sleep 2
done
echo

echo "==> Warning: gateway health check timed out (services may still be starting)"
compose ps
exit 1
