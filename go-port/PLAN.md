# Go port of enforce-label-action — plan

Source article: https://full-stack.blend.com/how-we-write-github-actions-in-go.html

## What the article recommends (and what applies here)

- Keep `main.go` tiny: build the action, parse inputs into a config struct, call a testable `Run`.
- Use `github.com/sethvargo/go-githubactions` (`githubactions.New()`), pass the `*Action` around — no globals.
- Tests inject `WithWriter(buf)` and `WithGetenv(map)` so inputs/log output are asserted without touching the real env.
- Ship **static precompiled binaries** (`CGO_ENABLED=0 go build -ldflags="-s -w"`), not "build at run time".
  Blend rejects Docker-build-per-run (slow) and composite+setup-go (slow, clobbers caller's Go version).
- Blend publishes binaries + a small Node shim (`invoke-binary.js`, `using: node*`) to a release branch.

## Decision needed: how the action is delivered

This repo is currently `using: docker` with `image: Dockerfile` (runner builds the image every run — exactly the slowness the article warns about, though today's image is small).

| Option | Runtime cost | Notes |
|---|---|---|
| A. Article approach: node shim + committed binaries | Fastest (no image build/pull) | Binaries committed per OS/arch; use `node24` not the article's `node16`; needs release-branch/tag flow |
| B. Docker, `FROM scratch` + `COPY` prebuilt binary | Runner still builds a tiny image (~1s) | Minimal change to existing e2e test; linux-only (fine for most label-enforcement users) |
| C. Docker with multi-stage Go build | Slowest (compiles Go on every run) | Not recommended |

**Recommendation: A**, with B as the fallback if you want to stay linux/Docker-only. Everything under "Layout", "Port" and "Tests" below is identical for both; only "Packaging" differs.

## Layout (all inside `go-port/`)

```
go-port/
├── PLAN.md
├── go.mod                       # module github.com/<owner>/enforce-label-action
├── action.yml                   # same inputs as today
├── cmd/enforce-label/main.go    # thin: New() -> config -> Run -> Fatalf on error
├── internal/enforce/
│   ├── config.go                # NewFromInputs(*Action) (Config, error)
│   ├── enforce.go               # Run(action, Config, Event) error — the three checks
│   ├── event.go                 # parse GITHUB_EVENT_NAME + GITHUB_EVENT_PATH payload
│   └── enforce_test.go          # table tests, mirrors src/__tests__/run.test.ts
├── invoke-binary.js             # (option A) OS/arch -> spawnSync binary, stdio inherited
├── scripts/build.sh             # cross-compile linux/darwin/windows x amd64/arm64
├── e2e/run.sh                   # adapted copy of the existing e2e harness
└── .golangci.yml                # optional lint
```

## Port: behaviour to preserve (from src/run.ts)

1. Log `Event name: <name>`; if not `pull_request` → fail `Invalid event: <name>, it should be use on pull_request` and stop. (Keep the typo'd message for compatibility.)
2. Labels come from `payload.pull_request.labels[].name`. Parse the event JSON at `GITHUB_EVENT_PATH` into a minimal struct; a missing/empty labels list is an empty slice (the JS would throw — a small intentional improvement).
3. Inputs `REQUIRED_LABELS_ANY`, `REQUIRED_LABELS_ALL`, `BANNED_LABELS` are comma-split, **not trimmed** (matches today; decide whether to trim — flag as a behaviour change if so). Empty string → empty list.
4. Checks, in order, each independent (all three can report errors; none short-circuits):
   - ANY: non-empty list and no PR label in it → fail with `*_DESCRIPTION` or default `Please select one of the required labels for this PR: <list>`.
   - ALL: not every required label present → `All labels are required for this PR: <list>`.
   - BANNED: first PR label found in banned list → `<name> label is banned`.
5. Failure = `::error::<msg>` annotation (`action.Errorf`) and a non-zero exit at the end. Note `setFailed` in JS prints the annotation immediately and sets exit code 1 while continuing, so use `action.Errorf` per failure and return a combined error / `os.Exit(1)` after all checks.
6. Input names: runner exposes `INPUT_REQUIRED_LABELS_ANY` etc.; go-githubactions `GetInput("REQUIRED_LABELS_ANY")` upper-cases and handles this.

## Tests

- Unit: table-driven over event name, labels, inputs → expected error annotations (via `WithWriter` buffer + `WithGetenv` map). Port every case in `src/__tests__/run.test.ts`.
- e2e: reuse `e2e/run.sh` cases (pass/fail/banned/wrong event, plus assert `::error::` annotation) against the built artifact — via `docker build` for B, or via `node invoke-binary.js` with env vars for A.

## Packaging & CI (option A)

- `scripts/build.sh` emits `main-<os>-<arch>` binaries (`CGO_ENABLED=0 -trimpath -ldflags="-s -w"`).
- `action.yml`: `runs: { using: node24, main: invoke-binary.js }`.
- CI job: `go vet`, `golangci-lint`, `go test ./...`, build all targets, run e2e; on tag, commit binaries to a release branch/tag (floating `v3` tag as today's 3.x line implies).
- CI check that committed binaries match source is not reproducible-friendly; prefer building them only in the release workflow rather than diffing like `dist/` today.
- Pin all actions by SHA (repo uses zizmor); add `setup-go` pinned with `go-version-file: go-port/go.mod`.

## Milestones

1. `go mod init`, config + event parsing, `Run` with unit tests (parity with Jest suite).
2. `cmd/enforce-label/main.go` + local run via `INPUT_*`/`GITHUB_*` env.
3. e2e script green against the built binary.
4. Packaging (shim or Dockerfile), `action.yml`, build script.
5. CI workflow + release flow; README note on the 3.x Go port; decide fate of the JS sources (delete on cutover).

## Open questions

- A vs B delivery (recommend A)?
- Trim whitespace around comma-separated labels (behaviour change) — yes/no?
- Should the Go action live permanently in `go-port/`, or move to repo root at cutover (action.yml must be at root to be consumed as `owner/repo@v3`)?
- Platforms to ship: linux-only, or full matrix?
