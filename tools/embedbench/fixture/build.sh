#!/usr/bin/env bash
# Builds the evaluation bench's store from openrecord's own docs: every docs/rationale/*.md named in
# src/decisions.tsv becomes a decision, and every src/specs/*.md a spec. Records are written through a
# freshly built binary in a temporary git repository, so every hash is stamped and the store validates;
# the result replaces fixture/store/. Nothing outside that temporary directory and fixture/store/ is
# written: CLAUDE_CONFIG_DIR points into the temporary directory too.
#
#   MISE_GO_VERSION=1.26.11 tools/embedbench/fixture/build.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../../.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export CLAUDE_CONFIG_DIR="$work/claude"

go build -o "$work/openrecord" "$repo/cmd/openrecord"
or() { "$work/openrecord" "$@" >/dev/null; }

project="$work/project"
mkdir -p "$project"
cd "$project"
git init -q

declare_component() { # id path title description
  mkdir -p "$2" && touch "$2/.keep"
  or component add "$1" --path "$2" --title "$3" --description "$4"
}
declare_component core cmd "Core" "The product as a whole: its principles and how its code is organised. Descend here for choices that span every command."
declare_component records internal/records "Records and the store" "The store, its two kinds of record, their formats, how they are written and validated. Descend here if you touch records, components, levels or validation."
declare_component search internal/search "Search" "Finding records by wording, meaning and ranking, and reviewing what was served. Descend here if you touch search or review."
declare_component runs internal/runs "Runs" "Runs, tasks, gaps, the roadmap and compliance. Descend here if you touch how code changes are planned, done and recorded."
declare_component guard internal/guard "Guard" "The Claude Code guard and its hooks. Descend here if you touch what an agent is allowed to do in a protected session."
declare_component verify internal/verify "Verification" "Checks, sandboxes and annotations. Descend here if you touch how records are verified against code."
declare_component setup internal/setup "Setup" "Installing, deploying the skills and preparing search. Descend here if you touch deploy, protect or the search tools."

or actor add maintainer --kind human --description "The developer who owns the project and its records."
or actor add agent-harness --kind external-system --description "The coding agent's harness, which runs tool calls and ends turns."

# Every level the decisions are filed in, plus the two spec types used.
cut -f2 "$here/src/decisions.tsv" | xargs -n1 dirname | sort -u | while read -r level; do
  or level add "$level"
done
or level add specs/flow
or level add specs/process

# A rationale doc becomes a decision body: no title line, no Related or History section, and
# "Alternatives considered" renamed to the decision format's "Alternatives".
rationale_body() {
  awk 'NR == 1 { next }
       /^## (Related|History)/ { exit }
       /^## Alternatives considered/ { print "## Alternatives"; next }
       { print }' "$repo/docs/rationale/$1" | sed '/./,$!d'
}

while IFS=$'\t' read -r source path title description; do
  or record write "$path" --title "$title" --description "$description" \
    --body "$(rationale_body "$source")"
done < "$here/src/decisions.tsv"

# A spec source is a header of `key: value` lines, a `---` line, and the body.
for source in "$here"/src/specs/*.md; do
  header="$(sed '/^---$/q' "$source" | sed '$d')"
  body="$(sed '1,/^---$/d' "$source" | sed '/./,$!d')"
  field() { printf '%s\n' "$header" | sed -n "s/^$1: //p"; }
  args=(record write "$(field path)" --title "$(field title)" --description "$(field description)")
  for component in $(field components); do args+=(--components "$component"); done
  for actor in $(field initiated-by); do args+=(--initiated-by "$actor"); done
  args+=(--body "$body")
  or "${args[@]}"
done

"$work/openrecord" validate >/dev/null

rm -rf "$here/store"
mkdir -p "$here/store"
cp -r .openrecord/. "$here/store/"
rm -rf "$here/store/.env" "$here/store/.gitignore" "$here/store/.searches" "$here/store/.qmd"
find "$here/store" -name '*.md' | wc -l | xargs printf 'wrote %s markdown files to fixture/store\n'
