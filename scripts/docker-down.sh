#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"
# shellcheck disable=SC1091
source "${ROOT_DIR}/scripts/lib/compose.sh"

REMOVE_VOLUMES="${1:-}"

echo "==> Stopping Open Insurance stack"
if [[ "${REMOVE_VOLUMES}" == "--volumes" || "${REMOVE_VOLUMES}" == "-v" ]]; then
  compose down -v --remove-orphans
  echo "==> Volumes removed"
else
  compose down --remove-orphans
fi

echo "==> Stack stopped"
