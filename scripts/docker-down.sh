#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

REMOVE_VOLUMES="${1:-}"

echo "==> Stopping Open Insurance stack"
if [[ "${REMOVE_VOLUMES}" == "--volumes" || "${REMOVE_VOLUMES}" == "-v" ]]; then
  docker compose down -v --remove-orphans
  echo "==> Volumes removed"
else
  docker compose down --remove-orphans
fi

echo "==> Stack stopped"
