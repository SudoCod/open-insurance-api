#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"
# shellcheck disable=SC1091
source "${ROOT_DIR}/scripts/lib/compose.sh"

SERVICES=("$@")
if [[ ${#SERVICES[@]} -eq 0 ]]; then
  SERVICES=(identity application storage gateway)
fi

echo "==> Building images: ${SERVICES[*]}"
compose build "${SERVICES[@]}"
echo "==> Build complete"
