#!/usr/bin/env bash
# Build the binaries for the Kubernetes versions in mods/, which are embedded with the embed_engines tag.
# Usage: scripts/build-engines.sh <os>/<arch>...
set -euo pipefail
cd "$(dirname "$0")/.."

for platform in "$@"; do
  os=${platform%/*}
  arch=${platform#*/}
  dir=internal/engine/bin/${os}_${arch}
  rm -rf "$dir"
  mkdir -p "$dir"
  for mod in mods/k8s*.mod; do
    name=$(basename "$mod" .mod)
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -modfile="$mod" -tags="$name" -trimpath -ldflags="-w -s" \
      -o "$dir/kaptest-$name" ./internal/main.go
    gzip -n "$dir/kaptest-$name"
  done
done
