#!/usr/bin/env bash
# orlab-claude.sh — sessionbench's default runner: one headless Claude Code
# session as the lab user orlab, in the project given as $1, with the prompt
# on stdin. Prints the session's stream-json on stdout.
#
# The session may read and run commands (it needs `openrecord search`), and
# never edits: Edit and Write are not allowed. creds.env gives `openrecord`
# its OPENROUTER_API_KEY.
set -euo pipefail
[ $# -eq 1 ] || { echo "usage: orlab-claude.sh <project dir in orlab's home>" >&2; exit 2; }
project="$(printf '%q' "$1")"
exec sudo -n -iu orlab bash -lc "set -a; . ~/creds.env; set +a; cd $project && claude -p --output-format stream-json --verbose --allowedTools 'Bash Read Glob Grep'"
