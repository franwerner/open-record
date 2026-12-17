#!/usr/bin/env bash
# Claude Code PostToolUse hook of this repository (.claude/settings.json): after Claude edits a case file
# under evals/cases/, or a simulated person's file (evals/fixtures/<fixture>/people/<name>.md), run eval lint on it and hand any problem back to Claude (exit 2), so a wrongly written
# case is fixed at once. It runs this repository's own lint, never the openrecord binary (openrecord is
# never installed where it is developed). Whatever it cannot do — no Node, no dependencies installed, input
# it does not understand — it says on stderr and lets the session go on (exit 0).
set -uo pipefail

repo="${CLAUDE_PROJECT_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
input="$(cat)"

if ! command -v node >/dev/null 2>&1; then
  echo "evals lint hook: node is not in PATH; case files were not checked" >&2
  exit 0
fi
file="$(printf '%s' "$input" | node -e 'let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{try{const j=JSON.parse(s);process.stdout.write(String(j.tool_input?.file_path??""))}catch{}})')"

case "$file" in
  "$repo"/evals/cases/*.yaml | "$repo"/evals/fixtures/*/people/*.md) ;;
  *) exit 0 ;;
esac
[ -f "$file" ] || exit 0

if [ ! -d "$repo/evals/node_modules/yaml" ]; then
  echo "evals lint hook: evals/node_modules is missing (run scripts/check.sh eval lint once); $file was not checked" >&2
  exit 0
fi

if ! out="$(cd "$repo/evals" && node harness/lint.ts "$file" 2>&1)"; then
  printf '%s\n' "$out" >&2
  exit 2
fi
exit 0
