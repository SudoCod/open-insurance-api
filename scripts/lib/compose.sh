#!/usr/bin/env bash

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck disable=SC1091
source "${ROOT_DIR}/scripts/lib/port-forward-check.sh"

_HOST_NETWORK_RESOLVED=""

resolve_host_network() {
  if [[ -n "${_HOST_NETWORK_RESOLVED}" ]]; then
    echo "${_HOST_NETWORK_RESOLVED}"
    return
  fi
  if [[ "${DOCKER_HOST_NETWORK:-}" == "1" ]]; then
    _HOST_NETWORK_RESOLVED="1"
    echo "1"
    return
  fi
  if [[ "${DOCKER_HOST_NETWORK:-}" == "0" ]]; then
    if ! docker_port_forward_works; then
      echo "==> Docker port forwarding is broken on this host; using host networking." >&2
      echo "==> For a permanent fix run: sudo ./scripts/fix-docker-proxy.sh" >&2
      _HOST_NETWORK_RESOLVED="1"
      echo "1"
      return
    fi
    _HOST_NETWORK_RESOLVED="0"
    echo "0"
    return
  fi
  if docker_port_forward_works; then
    _HOST_NETWORK_RESOLVED="0"
    echo "0"
  else
    echo "==> Docker port forwarding is broken on this host; using host networking." >&2
    echo "==> For a permanent fix run: sudo ./scripts/fix-docker-proxy.sh" >&2
    _HOST_NETWORK_RESOLVED="1"
    echo "1"
  fi
}

compose_files() {
  local files=(-f docker-compose.yml)
  if [[ -f .env ]]; then
    set -a
    # shellcheck disable=SC1091
    source .env
    set +a
  fi
  if [[ "$(resolve_host_network)" == "1" ]]; then
    files+=(-f docker-compose.host.yml)
  fi
  printf '%s\n' "${files[@]}"
}

compose() {
  local args=()
  while IFS= read -r file; do
    args+=("$file")
  done < <(compose_files)
  docker compose "${args[@]}" "$@"
}
