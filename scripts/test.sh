#!/usr/bin/env bash
# Run the tests against all the supported Kubernetes versions.
set -euo pipefail
cd "$(dirname "$0")/.."

echo "=== default"
go test -v ./...
for mod in mods/k8s*.mod; do
  name=$(basename "$mod" .mod)
  echo "=== $name"
  go test -v -modfile="$mod" -tags="$name" ./...
done
