#!/usr/bin/env bash
# Start one disposable Emulator 1.5.63 on loopback. Never use a supplied endpoint.
set -euo pipefail
if [[ -n "${SPANNER_EMULATOR_HOST:-}" ]]; then
  echo "Unset SPANNER_EMULATOR_HOST before running L2" >&2
  exit 1
fi
image=gcr.io/cloud-spanner-emulator/emulator:1.5.63@sha256:914500962181ddda88e9a9e4ab58dc2115abbe82920c82989a7e1def05f998a2
id=$(docker run -d -p 127.0.0.1::9010 "$image")
cleanup() {
  result=$?
  if (( result != 0 )); then docker logs --tail 30 "$id" >&2 || true; fi
  docker rm -f "$id" >/dev/null || exit 1
  echo "Removed the compatibility emulator"
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
endpoint=$(docker port "$id" 9010/tcp)
[[ "$endpoint" =~ ^127\.0\.0\.1:[0-9]+$ ]]
export SPANNER_EMULATOR_HOST="$endpoint"
python3 - <<'PY'
import os
import socket
import time

port = int(os.environ["SPANNER_EMULATOR_HOST"].split(":")[1])
deadline = time.monotonic() + 60
while True:
    try:
        with socket.create_connection(("127.0.0.1", port), timeout=1):
            break
    except OSError:
        if time.monotonic() >= deadline:
            raise
        time.sleep(0.25)
PY
# The first suite creates the instance and seeds Items for the legacy reader.
go test -short=false -count=1 -timeout=7m -mod=readonly -v ./checks
go -C legacy test -short=false -count=1 -timeout=2m -mod=readonly -v .
