#!/usr/bin/env bash
# Stage the minimal tree consumers need into the directory given as $1:
# action.yml, the node shim, binaries, checksums, LICENSE and README.
# Run scripts/build.sh first.
set -euo pipefail
cd "$(dirname "$0")/.."

out="${1:?usage: stage-release.sh <output-dir>}"
[ -d bin ] || { echo "bin/ missing: run scripts/build.sh first" >&2; exit 1; }

rm -rf "$out"
mkdir -p "$out/bin"
cp action.yml invoke-binary.js "$out/"
cp ../LICENSE ../README.md "$out/"
cp bin/* "$out/bin/"
(cd "$out" && sha256sum bin/* > SHA256SUMS)
echo "staged $(ls "$out/bin" | wc -l) binaries in $out"
