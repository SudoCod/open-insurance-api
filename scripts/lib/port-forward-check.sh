#!/usr/bin/env bash
# Returns 0 when Docker publishes ports correctly to the host, 1 when broken.

docker_port_forward_works() {
  local test_port=19876
  local cid

  if ! cid="$(
    docker run -d --rm --name oi-pf-test \
      -p "127.0.0.1:${test_port}:8080" \
      hashicorp/http-echo:0.2.3 \
      -listen=:8080 -text=ok 2>/dev/null
  )"; then
    return 1
  fi

  sleep 0.5
  local ok=1
  if curl -sf --connect-timeout 1 --max-time 2 "http://127.0.0.1:${test_port}/" >/dev/null 2>&1; then
    ok=0
  fi

  docker rm -f oi-pf-test >/dev/null 2>&1 || true
  return "${ok}"
}
