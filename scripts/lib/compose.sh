#!/usr/bin/env bash

compose_files() {
  local files=(-f docker-compose.yml)
  if [[ -f .env ]]; then
    set -a
    # shellcheck disable=SC1091
    source .env
    set +a
  fi
  if [[ "${DOCKER_HOST_NETWORK:-}" == "1" ]]; then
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
