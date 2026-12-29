#!/usr/bin/env bash
# Run from the repository root. Never rely on a globally installed generator.
set -euo pipefail
bin="$PWD/.tmp/bin"
mkdir -p "$bin"
src=$(mktemp -d "$PWD/.tmp/upstream.XXXXXXXX")
trap 'rm -rf -- "$src"' EXIT
export GOWORK=off
for ref in release main; do
  sha=$(python3 -c 'import json,sys; print(json.load(open("cases/sqlc/expected.json"))["commits"][int(sys.argv[1]=="main")])' "$ref")
  [[ "$sha" =~ ^[0-9a-f]{40}$ ]]
  echo "Building sqlc $ref at $sha"
  git init -q "$src/$ref"
  (
    cd "$src/$ref"
    git fetch --quiet --depth=1 https://github.com/sqlc-dev/sqlc.git "$sha"
    git checkout --quiet --detach FETCH_HEAD
    test "$(git rev-parse HEAD)" = "$sha"
    go build -mod=readonly -buildvcs=true -o "$bin/sqlc-$ref" ./cmd/sqlc
  )
done
for version in v0.11.0 v0.7.0; do
  echo "Building yo $version"
  GOBIN="$bin/$version" go install "go.mercari.io/yo@$version"
done
