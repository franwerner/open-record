#!/usr/bin/env bash
# Local CI entry point. No GitHub Actions involved — this is the same check a
# developer runs before a commit (`fast`) and the same check that proves a
# task finished (`ai`).
#
#   scripts/check.sh fast                 gofmt -l, go vet, golangci-lint, go mod
#                                          tidy -diff/verify, govulncheck, go test
#                                          (uncached, evals' tests included),
#                                          go test -race; eval lint
#   scripts/check.sh ai [scenario ...]     fast, then every e2e-ai scenario
#                                          (default: all e2e-ai/scenarios/[0-9]*.md)
#   scripts/check.sh ai 02-integrity --record same, but records the verdict
#   scripts/check.sh eval <case> [flags]  runs an eval case under evals/cases/
#                                          (sessions as orlab), records it in its
#                                          history and compares it with the last run
#   scripts/check.sh eval compare <case>   compares its last two recorded runs
#   scripts/check.sh eval lint [FILE...]   checks case files, no session opened
set -euo pipefail

CALLER_PWD="$PWD"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/.." && pwd)"
cd "$REPO"

usage() {
  cat >&2 <<'EOF'
usage:
  scripts/check.sh fast
  scripts/check.sh ai [scenario ...] [--record]
  scripts/check.sh eval <case> [--trials N] [--concurrency N] [--filter REGEX] [--from FILE] [--no-record] [--no-refresh]
  scripts/check.sh eval compare <case> [BEFORE.json AFTER.json]
  scripts/check.sh eval lint [FILE...]
EOF
  exit 1
}

run_fast() {
  echo "==> gofmt -l ."
  local unformatted
  unformatted="$(gofmt -l .)"
  if [ -n "$unformatted" ]; then
    printf 'not gofmt-ed:\n%s\n' "$unformatted" >&2
    return 1
  fi
  echo "    clean"

  echo "==> go vet ./..."
  go vet ./...

  "$REPO/scripts/tools.sh"
  echo "==> golangci-lint run ./... (.golangci.yml)"
  "$REPO/.tools/bin/golangci-lint" run ./...

  echo "==> go mod tidy -diff, go mod verify"
  go mod tidy -diff
  go mod verify

  # A known vulnerability in a dependency or in the Go release itself that
  # this code actually reaches fails the check; one it never calls does not.
  echo "==> govulncheck ./..."
  "$REPO/.tools/bin/govulncheck" ./...

  # -count=1: the e2e suite builds the binary itself, so Go's test cache
  # cannot see a change under internal/ and would replay a stale pass.
  echo "==> go test -count=1 ./..."
  go test -count=1 ./...

  # The race detector over the packages with unit tests; e2e drives the
  # built binary, which -race would not instrument.
  echo "==> go test -race -count=1 ./internal/... ."
  go test -race -count=1 ./internal/... .

  evals_static
}

# evals/ (evals/README.md): the eval binary is built from evals/cmd/eval into
# .tools/bin/ inside the repository, so it can run from the caller's directory
# (go run only runs inside the module); nothing is installed for the user.
evals_build() {
  (cd "$REPO" && go build -o "$REPO/.tools/bin/eval" ./evals/cmd/eval)
}

# The evals' own check that `go test ./...` does not make, no session opened:
# eval lint over every case file and simulated person (part of fast).
evals_static() {
  evals_build
  echo "==> evals: eval lint"
  "$REPO/.tools/bin/eval" lint
}

run_eval() {
  [ $# -ge 1 ] || usage
  if [ "$1" = "lint" ]; then
    shift
    evals_build
    (cd "$CALLER_PWD" && "$REPO/.tools/bin/eval" lint "$@")
    return
  fi
  echo "==> evals: go test ./evals/..."
  local tested
  if ! tested="$(go test ./evals/... 2>&1)"; then
    printf '%s\n' "$tested" >&2
    return 1
  fi
  evals_static
  echo "==> evals: $*"
  # From the caller's directory, so a path given to --from or compare is theirs.
  (cd "$CALLER_PWD" && "$REPO/.tools/bin/eval" "$@")
}

run_ai() {
  local record=0
  local scenarios=()
  for arg in "$@"; do
    if [ "$arg" = "--record" ]; then
      record=1
    else
      scenarios+=("$arg")
    fi
  done

  echo "==> scripts/check.sh fast (precondition for ai)"
  run_fast

  echo "==> evals/lab/refresh.sh"
  "$REPO/evals/lab/refresh.sh"

  if [ "${#scenarios[@]}" -eq 0 ]; then
    local f
    for f in "$REPO"/e2e-ai/scenarios/[0-9]*.md; do
      [ -e "$f" ] || continue
      scenarios+=("$(basename "$f")")
    done
  fi

  if [ "${#scenarios[@]}" -eq 0 ]; then
    echo "no AI scenarios found under e2e-ai/scenarios/" >&2
    return 1
  fi

  local record_flag=()
  if [ "$record" -eq 1 ]; then
    record_flag=(--record)
  fi

  local failures=0
  local name
  for name in "${scenarios[@]}"; do
    local path="$name"
    case "$path" in
      */*) : ;;
      *) path="$REPO/e2e-ai/scenarios/$name" ;;
    esac
    case "$path" in
      *.md) : ;;
      *) path="$path.md" ;;
    esac

    echo "==> e2e-ai/run.sh $path ${record_flag[*]:-}"
    if ! "$REPO/e2e-ai/run.sh" "$path" "${record_flag[@]}"; then
      echo "    FAIL: $path" >&2
      failures=$((failures + 1))
    fi
  done

  if [ "$failures" -gt 0 ]; then
    echo "==> $failures scenario(s) failed" >&2
    return 1
  fi
  echo "==> all scenarios passed"
}

[ $# -ge 1 ] || usage

cmd="$1"
shift
case "$cmd" in
  fast)
    [ $# -eq 0 ] || usage
    run_fast
    ;;
  eval)
    run_eval "$@"
    ;;
  ai)
    run_ai "$@"
    ;;
  *)
    usage
    ;;
esac
