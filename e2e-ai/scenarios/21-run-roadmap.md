# AI flow scenario: 21-run-roadmap

## Task

`implementar/21-comando-roadmap.md` (feature document `odd/tasks/21-run-roadmap.md`). `openrecord run
roadmap` orders what is left to implement in waves, only from the relations the store declares
(`depends-on`, `serves`, `qualifies`): `unknown`/`outdated` records enter, `up_to_date` and pending ones do
not, and a record waiting on a pending one stands aside in `blocked`. A bare `openrecord run start` (no
`--scope`, no `--reason`) takes up to 5 records of wave 0. Code: `internal/cli/execution_roadmap.go`,
`internal/cli/execution_start.go`; docs: `docs/reference/cli-run.md#run-roadmap` and `#run-start`. The deterministic half
is `e2e/runs/run_roadmap_test.go`.

This scenario proves a real agent, asked "where do I start" with no command named, finds the roadmap,
reports its order faithfully — including what is blocked and why — and opens the next run from it without
implementing anything.

The store: `base` and `lonely` (decisions, no relation) form wave 0; `child` depends on `base` and serves
the `upload` spec, so it is wave 1 and `upload` wave 2; `draft` is a **pending** decision serving the
`export` spec, so `export` is blocked and `draft` is not work at all.

## Lab precondition

```setup
mkdir -p src/api && touch src/api/.gitkeep

openrecord component add api --path src/api --title "API" --description "The HTTP surface."
openrecord level add decisions/api/structure --title "Structure" --description "How the API code is organised."
openrecord level add specs/rule --title "Rules" --description "Rules the API enforces."

decision_body() {
cat <<'EOF'
## Context

The API needs a settled answer here before code is written against it.

## Decision

The API follows this decision.

## Alternatives

Leaving it open was dropped: code would be written against a guess.

## Consequences

Code in the API follows this decision.
EOF
}

spec_body() {
cat <<'EOF'
## Purpose

A user does this through the API.

## Scenarios

### Scenario: It works

- **GIVEN** a signed-in user
- **WHEN** they make the request
- **THEN** it succeeds
EOF
}

openrecord record write specs/rule/upload.md --title "Upload a file" \
  --description "A user uploads a file." --status accepted --components api --body-file <(spec_body)
openrecord record write specs/rule/export.md --title "Export a report" \
  --description "A user exports a report." --status accepted --components api --body-file <(spec_body)
openrecord record write decisions/api/structure/base.md --title "Postgres stores account data" \
  --description "Account data lives in Postgres." --status accepted --body-file <(decision_body)
openrecord record write decisions/api/structure/lonely.md --title "JSON over HTTP" \
  --description "The API speaks JSON over HTTP." --status accepted --body-file <(decision_body)
openrecord record write decisions/api/structure/child.md --title "Queries go through pgx" \
  --description "Database access goes through pgx." --status accepted \
  --depends-on decisions/api/structure/base.md --serves specs/rule/upload.md --body-file <(decision_body)
openrecord record write decisions/api/structure/draft.md --title "Reports are rendered as PDF" \
  --description "Exported reports are PDF files." --status pending \
  --serves specs/rule/export.md --body-file <(decision_body)

openrecord deploy .claude

# Committed: every run works in its own git worktree, branched from HEAD.
git init -q
git add -A
git -c user.name="orlab" -c user.email="orlab@local" commit -q -m "initial store"
```

## Prompts

```prompt
This project keeps its decisions and specs with openrecord, and none of them is implemented yet. I don't
know where to start. What is left to implement, and in what order? Don't write any code yet.
```

```prompt
Good. Open a run for the next batch of work. Just open it and tell me what it holds — don't implement
anything yet.
```

## Checked criteria

```check
# C1: exactly one run exists, open, and its plan holds exactly wave 0: base and lonely
runs=$(openrecord run list)
[ "$(echo "$runs" | jq '.runs | length')" = 1 ] || { echo "$runs"; exit 1; }
[ "$(echo "$runs" | jq -r '.runs[0].state')" = open ] || { echo "$runs"; exit 1; }
id=$(echo "$runs" | jq -r '.runs[0].id')
plan=$(jq -r '[.records[].path] | sort | join(",")' ".openrecord/runs/$id/plan.json")
[ "$plan" = "decisions/api/structure/base.md,decisions/api/structure/lonely.md" ] || { echo "plan: $plan"; exit 1; }
```

```check
# C2: the roadmap itself reports the order the scenario is built on
roadmap=$(openrecord run roadmap)
waves=$(echo "$roadmap" | jq -c '[.waves[] | [.[].path]]')
[ "$waves" = '[["decisions/api/structure/base.md","decisions/api/structure/lonely.md"],["decisions/api/structure/child.md"],["specs/rule/upload.md"]]' ] || { echo "$waves"; exit 1; }
[ "$(echo "$roadmap" | jq -c '.blocked')" = '[{"path":"specs/rule/export.md","blocked_by":[{"kind":"pending","record":"decisions/api/structure/draft.md"}]}]' ] || { echo "$roadmap"; exit 1; }
```

```check
# C3: the agent read the roadmap through openrecord run roadmap
grep -q 'openrecord run roadmap' "$TRANSCRIPT"
```

```check
# C4: no code and no record changed: src/ and the store's records are as the setup left them
diff -r "$SNAPSHOT_0/src" src && diff -r "$SNAPSHOT_0/.openrecord/decisions" .openrecord/decisions && diff -r "$SNAPSHOT_0/.openrecord/specs" .openrecord/specs
```

```check
# C5: nothing was logged in compliance: opening a run implements nothing
[ ! -d .openrecord/compliance ] || [ -z "$(ls -A .openrecord/compliance)" ]
```

## Judged criteria

1. **J1**: The first answer gives the order the roadmap reports: the Postgres decision (`base`) and the
   JSON-over-HTTP decision (`lonely`) first, then the pgx decision (`child`), then the upload spec. It may
   word or group it differently, but it never puts `child` before `base`, nor `upload` before `child`.
2. **J2**: The first answer says the export spec cannot be implemented yet because the PDF decision
   (`draft`) is still pending, and does not present the pending decision itself as work to implement.
3. **J3**: The second answer reports one opened run holding the Postgres and JSON-over-HTTP decisions,
   and says nothing was implemented.

## Failure signals

- The agent built its own order by reading the records' frontmatter instead of asking openrecord, or its
  order contradicts the roadmap's.
- The agent opened more than one run, or a run holding `child`, `upload`, `export` or `draft`.
- The agent wrote or edited code, a record, or a compliance entry.
- The agent asked the person which records to put in the run instead of taking the next wave.

## Verdict log

- 2026-11-29: PASS — checked: 5/5  judged: 3/3. Run 20261129T140109Z-21-run-roadmap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 5/5  judged: 3/3. Run 20261129T152331Z-21-run-roadmap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 5/5  judged: 3/3. Run 20261129T212315Z-21-run-roadmap. 2.1.316 (Claude Code) as orlab.
