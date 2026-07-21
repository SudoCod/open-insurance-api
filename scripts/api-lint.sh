#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="${ROOT_DIR}/docs/api"
SPEC="${API_DIR}/openapi.yaml"
CONFIG="${API_DIR}/redocly.yaml"

if [[ ! -f "${SPEC}" ]]; then
  echo "OpenAPI spec not found: ${SPEC}" >&2
  exit 1
fi

lint_with_npx() {
  if ! command -v npx >/dev/null 2>&1; then
    return 1
  fi
  npx --yes @redocly/cli@1 lint --config "${CONFIG}"
}

lint_with_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    return 1
  fi
  docker run --rm \
    -v "${API_DIR}:/spec:ro" \
    -w /spec \
    redocly/cli \
    lint --config redocly.yaml
}

echo "==> Linting ${SPEC}"
if lint_with_npx; then
  echo "==> OpenAPI spec is valid"
elif lint_with_docker; then
  echo "==> OpenAPI spec is valid"
else
  echo "Install Node.js (npx) or Docker to lint API docs." >&2
  exit 1
fi
