#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="${ROOT_DIR}/docs/api"
SPEC="${API_DIR}/openapi.yaml"
CONFIG="${API_DIR}/redocly.yaml"
PORT="${API_DOCS_PORT:-8089}"

if [[ ! -f "${SPEC}" ]]; then
  echo "OpenAPI spec not found: ${SPEC}" >&2
  exit 1
fi

preview_with_npx() {
  if ! command -v npx >/dev/null 2>&1; then
    return 1
  fi
  echo "==> Preview at http://localhost:${PORT}"
  exec npx --yes @redocly/cli@1 preview-docs "${SPEC}" -p "${PORT}" --config "${CONFIG}"
}

preview_with_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    return 1
  fi
  echo "==> Preview at http://localhost:${PORT}"
  exec docker run --rm -it \
    -p "${PORT}:8080" \
    -v "${API_DIR}:/spec:ro" \
    redocly/cli \
    preview-docs -h 0.0.0.0 -p 8080 /spec/openapi.yaml --config /spec/redocly.yaml
}

if preview_with_npx; then
  :
elif preview_with_docker; then
  :
else
  echo "Install Node.js (npx) or Docker to preview API docs." >&2
  exit 1
fi
