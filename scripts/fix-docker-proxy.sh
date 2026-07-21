#!/usr/bin/env bash
# Fix broken localhost port mappings on Docker 29.x (Arch Linux and others).
# Symptom: TCP connects to published ports (5432, 8000, etc.) but hangs with no response.
# Root cause: docker-proxy userland-proxy bug; disable it in the Docker daemon.
set -euo pipefail

DAEMON_JSON="/etc/docker/daemon.json"
BACKUP="${DAEMON_JSON}.bak.$(date +%Y%m%d%H%M%S)"

if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
  echo "This script must be run as root (e.g. sudo $0)." >&2
  exit 1
fi

if [[ -f "$DAEMON_JSON" ]]; then
  cp "$DAEMON_JSON" "$BACKUP"
  echo "Backed up existing config to $BACKUP"
  python3 - <<'PY'
import json
from pathlib import Path

path = Path("/etc/docker/daemon.json")
data = json.loads(path.read_text())
data["userland-proxy"] = False
path.write_text(json.dumps(data, indent=2) + "\n")
PY
else
  printf '%s\n' '{' '  "userland-proxy": false' '}' > "$DAEMON_JSON"
fi

echo "Updated $DAEMON_JSON:"
cat "$DAEMON_JSON"
echo
echo "Restarting Docker..."
systemctl restart docker
echo "Done. Redeploy the stack: make docker-deploy"
