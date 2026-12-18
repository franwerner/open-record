#!/usr/bin/env bash
# Local CI entry point. No GitHub Actions involved — this is the same check a
# developer runs before a commit (`fast`), and the evals that measure the
# product with agents (`eval`).
#
#   scripts/check.sh fast                 gofmt -l, go vet, golangci-lint, go mod
#                                          tidy -diff/verify, govulncheck, go test
#                                          (uncached, evals' tests included),
#                                          go test -race; eval lint
#   scripts/check.sh eval <case> [flags]  runs an eval case under evals/cases/
#                                          (sessions as orlab), records it in the
#                                          results database (evals/.data/) and
#                                          compares it with the last run
#   scripts/check.sh eval compare <case>   compares its last two recorded runs
#   scripts/check.sh eval lint [FILE...]   checks case files, no session opened
#   scripts/check.sh eval import           adds evals/history/ and evals/.runs/
#                                          to the results database
#   scripts/check.sh eval ui [--port N]    builds evals/ui/ and serves it on
#                                          127.0.0.1 (evals/README.md#the-ui)
set -euo pipefail

CALLER_PWD="$PWD"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/.." && pwd)"
cd "$REPO"

usage() {
  cat >&2 <<'EOF'
usage:
  scripts/check.sh fast
  scripts/check.sh eval <case> [--trials N] [--concurrency N] [--filter REGEX] [--model M] [--effort E] [--from FILE] [--no-record] [--no-refresh]
  scripts/check.sh eval compare <case> [BEFORE AFTER]
  scripts/check.sh eval lint [FILE...]
  scripts/check.sh eval import
  scripts/check.sh eval ui [--port N] [--allow-host NAME]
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

# The evals UI (evals/ui/), built inside the repository: npm ci when its lock
# is newer than its node_modules, then the build; nothing is installed for the
# user.
evals_ui_build() {
  command -v npm >/dev/null || { echo "eval ui needs Node and npm" >&2; return 1; }
  local ui="$REPO/evals/ui"
  if [ ! -d "$ui/node_modules" ] || [ "$ui/package-lock.json" -nt "$ui/node_modules/.package-lock.json" ]; then
    (cd "$ui" && npm ci --no-audit --no-fund)
  fi
  (cd "$ui" && npm run build)
}

run_eval() {
  [ $# -ge 1 ] || usage
  if [ "$1" = "ui" ] || [ "$1" = "import" ]; then
    evals_build
    [ "$1" = "ui" ] && evals_ui_build
    "$REPO/.tools/bin/eval" "$@"
    return
  fi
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
  *)
    usage
    ;;
esac
