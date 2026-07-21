#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

PROFILE="${1:-all}"

echo "==> Starting Open Insurance stack (profile: ${PROFILE})"

case "${PROFILE}" in
  infra)
    docker compose up -d postgres redis kafka temporal-postgresql temporal temporal-ui
    ;;
  services)
    docker compose up -d --build identity application storage gateway
    ;;
  all|*)
    docker compose up -d --build
    ;;
esac

echo
echo "==> Stack status"
docker compose ps
echo
echo "Gateway proxy:  http://localhost:${GATEWAY_PROXY_PORT:-8000}"
echo "Gateway admin:  http://localhost:${GATEWAY_ADMIN_PORT:-8001}"
echo "Temporal UI:    http://localhost:${TEMPORAL_UI_PORT:-8088}"
echo "Identity:       http://localhost:${IDENTITY_HTTP_PORT:-8081}/healthz"
echo "Application:    http://localhost:${APPLICATION_HTTP_PORT:-8082}/healthz"
echo "Storage:        http://localhost:${STORAGE_HTTP_PORT:-8083}/healthz"
