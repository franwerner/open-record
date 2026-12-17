#!/usr/bin/env bash
# Claude Code PostToolUse hook of this repository (.claude/settings.json): after Claude edits a case file
# under evals/cases/, or a simulated person's file (evals/fixtures/<fixture>/people/<name>.md), run eval lint
# on it and hand any problem back to Claude (exit 2), so a wrongly written case is fixed at once. It runs
# this repository's own lint, never the openrecord binary (openrecord is never installed where it is
# developed). Whatever it cannot do — no Go, a harness that does not build — it says on stderr and lets the
# session go on (exit 0).
#
# The eval binary is built into .tools/bin/eval (inside the repository, ignored by git) by `go build`, which
# relinks nothing when the harness has not changed, so the hook takes a fraction of a second after the first
# build; `go run` would link the binary again on every edit. The binary reads the hook's JSON and decides
# which files it checks (`eval lint --hook`).
set -uo pipefail

repo="${CLAUDE_PROJECT_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
input="$(cat)"
# The Go release the repository builds with (CLAUDE.md), for a Go managed by mise; for this process only.
export MISE_GO_VERSION="${MISE_GO_VERSION:-1.26.12}"

case "$input" in
  *'/evals/cases/'* | *'/people/'*) ;;
  *) exit 0 ;;
esac

if ! command -v go >/dev/null 2>&1; then
  echo "evals lint hook: go is not in PATH; case files were not checked" >&2
  exit 0
fi
if ! build="$(cd "$repo" && go build -o .tools/bin/eval ./evals/cmd/eval 2>&1)"; then
  printf 'evals lint hook: the eval harness does not build; case files were not checked:\n%s\n' "$build" >&2
  exit 0
fi

printf '%s' "$input" | "$repo/.tools/bin/eval" lint --hook
status=$?
[ "$status" -eq 2 ] && exit 2
exit 0
