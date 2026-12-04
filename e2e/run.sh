#!/usr/bin/env bash
# End-to-end test: build the action's Dockerfile and run it the way the runner does
# (inputs as INPUT_* env vars, event payload from GITHUB_EVENT_PATH).
# Needs dist/ to be built first (yarn buildForAction).
set -uo pipefail

cd "$(dirname "$0")/.."
IMAGE="${IMAGE:-enforce-label-action:e2e}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

docker build -t "$IMAGE" .

failures=0

# usage: expect <pass|fail> <description> <event-name> <labels-json> [ENV=VALUE ...]
expect() {
  local want="$1" desc="$2" event="$3" labels="$4"
  shift 4
  echo "{\"pull_request\":{\"labels\":$labels}}" > "$WORK/event.json"

  local env_args=()
  for kv in "$@"; do env_args+=(-e "$kv"); done

  # create + cp + start (not a bind mount) so this also works against a remote daemon
  local cid out code
  cid="$(docker create \
    -e GITHUB_EVENT_NAME="$event" \
    -e GITHUB_EVENT_PATH=/event.json \
    "${env_args[@]}" "$IMAGE")"
  docker cp "$WORK/event.json" "$cid:/event.json"
  out="$(docker start -a "$cid" 2>&1)"
  code=$?
  docker rm -f "$cid" >/dev/null

  local got=pass
  [ "$code" -ne 0 ] && got=fail
  # setFailed() must also emit the error annotation, not just a non-zero exit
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
expect fail "banned label present" pull_request '[{"name":"banned"}]' \
  "INPUT_BANNED_LABELS=banned"
expect fail "wrong event" push '[]' \
  "INPUT_REQUIRED_LABELS_ANY=bug"

[ "$failures" -eq 0 ] || { echo "$failures e2e case(s) failed"; exit 1; }
echo "all e2e cases passed"
