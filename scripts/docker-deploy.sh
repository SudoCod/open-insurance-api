#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

echo "==> Deploying Open Insurance stack"
./scripts/docker-build.sh
./scripts/docker-up.sh all

echo "==> Waiting for gateway health"
for i in {1..30}; do
  if curl -sf "http://localhost:${GATEWAY_PROXY_PORT:-8000}/identity/healthz" >/dev/null; then
    echo "==> Gateway is reachable"
    exit 0
  fi
  sleep 2
done

echo "==> Warning: gateway health check timed out (services may still be starting)"
docker compose ps
exit 1
