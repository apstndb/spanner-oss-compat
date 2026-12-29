#!/usr/bin/env bash
# A single local service per invocation. Do not reuse an existing endpoint.
set -euo pipefail
export GOWORK=off
if [[ -n "${SPANNER_EMULATOR_HOST:-}" ]]; then
  echo "Unset SPANNER_EMULATOR_HOST before running the compatibility tests" >&2
  exit 1
fi
target=${1:-}
case "$target" in
  emulator)
    port=9010
    export COMPAT_BACKEND=emulator
    set --
    ;;
  omni-lts|omni-r6)
    port=15000
    export COMPAT_BACKEND=omni
    set -- start-single-server --listen-addresses=0.0.0.0
    ;;
  *) echo "Usage: bash scripts/runtime.sh {emulator|omni-lts|omni-r6}" >&2; exit 2 ;;
esac
reporter="$(dirname "$0")/runtime_report.py"
image=$(python3 "$reporter" --image "$target")
echo "Compatibility image $image"
# Isolate both clients from caller-specific session overrides.
unset GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS \
      GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS_FOR_RW \
      GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS_PARTITIONED_OPS
mkdir -p .tmp/runtime
# Never reuse observations from an interrupted run of this target.
rm -f ".tmp/runtime/$target.json"
log=$(mktemp .tmp/runtime/test.XXXXXXXX)
id=
cleanup() {
  result=$?
  if [[ -n "$id" ]]; then
    if (( result != 0 )); then docker logs --tail 12 "$id" >&2 || true; fi
    docker rm -fv "$id" >/dev/null || exit 1
    echo "Removed the compatibility $target and its anonymous volumes"
  fi
  rm -f "$log"
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
# Keep the container ID for cleanup even if the service fails to start.
id=$(docker create -p "127.0.0.1::$port" "$image" "$@")
docker start "$id" >/dev/null
endpoint=$(docker port "$id" "$port/tcp")
# Bash 3.2 may continue after a standalone failed [[ ... ]] even with -e.
if [[ ! "$endpoint" =~ ^127\.0\.0\.1:[0-9]+$ ]]; then
  echo "Expected one IPv4 loopback port from Docker" >&2
  exit 1
fi
export SPANNER_EMULATOR_HOST="$endpoint"
# Keep the seeded Items database for the historical client in the second module.
if go test -short=false -count=1 -timeout=17m -mod=readonly -v ./checks >"$log" 2>&1 &&
   go -C legacy test -short=false -count=1 -timeout=2m -mod=readonly -v . >>"$log" 2>&1; then
  cat "$log"
  python3 "$reporter" "$target" "$image" < "$log"
else
  rc=$?
  cat "$log" >&2
  exit "$rc"
fi
