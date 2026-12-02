#!/usr/bin/env bash
# Cross-compile static binaries for every supported OS/arch into bin/.
set -euo pipefail
cd "$(dirname "$0")/.."

rm -rf bin
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os="${target%/*}"; arch="${target#*/}"
  ext=""; [ "$os" = windows ] && ext=".exe"
  out="bin/enforce-label-${os}-${arch}${ext}"
  echo "building $out"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags="-s -w" -o "$out" ./cmd/enforce-label
done
