#!/usr/bin/env bash
# End-to-end test: run the action the way the runner does (node shim, inputs as
# INPUT_* env vars, event payload from GITHUB_EVENT_PATH) on the current platform.
# Needs bin/ to be built first (scripts/build.sh).
set -uo pipefail

cd "$(dirname "$0")/.."
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
failures=0

# usage: expect <pass|fail> <description> <event-name> <labels-json> [ENV=VALUE ...]
expect() {
  local want="$1" desc="$2" event="$3" labels="$4"
  shift 4
  echo "{\"pull_request\":{\"labels\":$labels}}" > "$WORK/event.json"

  local out code
  # Keep the parent environment: node on Windows aborts if SystemRoot & co. are missing.
  out="$(env \
    GITHUB_EVENT_NAME="$event" GITHUB_EVENT_PATH="$WORK/event.json" \
    "$@" node invoke-binary.js 2>&1)"
  code=$?

  local got=pass
  [ "$code" -ne 0 ] && got=fail
  # failures must emit the error annotation, not just a non-zero exit
  if [ "$got" = fail ] && ! grep -q '^::error::' <<<"$out"; then
    got="fail-without-annotation"
  fi

  if [ "$got" = "$want" ]; then
    echo "ok   - $desc"
  else
    echo "FAIL - $desc (wanted $want, got $got, exit $code)"
    echo "$out" | sed 's/^/       /'
    failures=$((failures + 1))
  fi
}

expect pass "required label present" pull_request '[{"name":"bug"}]' \
  "INPUT_REQUIRED_LABELS_ANY=bug,enhancement"
expect fail "required label missing" pull_request '[{"name":"docs"}]' \
  "INPUT_REQUIRED_LABELS_ANY=bug,enhancement"
expect pass "all required present" pull_request '[{"name":"a"},{"name":"b"}]' \
  "INPUT_REQUIRED_LABELS_ALL=a,b"
expect fail "banned label present" pull_request '[{"name":"banned"}]' \
  "INPUT_BANNED_LABELS=banned"
expect fail "wrong event" push '[]' \
  "INPUT_REQUIRED_LABELS_ANY=bug"

[ "$failures" -eq 0 ] || { echo "$failures e2e case(s) failed"; exit 1; }
echo "all e2e cases passed"
