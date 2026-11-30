# AI flow scenario: 22-compliance-from-runs

## Task

[docs/rationale/compliance-is-computed.md](../../docs/rationale/compliance-is-computed.md) and [`run task done`](../../docs/reference/cli-run.md#run-task-done). A
run is the only way `compliance` is written, and there is no `compliance log`. `run task done`, closing
the last task covering a record, writes the event in the run's worktree, chosen from what the run's
tasks did: `implemented` when a covering task changed code, `adopted` when none did and the record was
never registered. `verified-with` lists only what actually verified it: `checks` for a check that
`enforces` the record and passed, `audit` for `--audited`, otherwise `none`. Code:
`internal/cli/execution_compliance.go`; docs: `docs/reference/cli-verify.md#compliance` and `#run-task-done`. The
deterministic half is `e2e/runs/run_compliance_test.go`.

This scenario proves that a real agent, asked to implement what is left with no compliance command named,
ends with the registry written by the binary itself: `implemented` for the record whose code it changed,
`adopted` for the one the code already satisfied — never by hand, never through a command that no longer
exists.

The store: `no-println` (a check enforces it; `upload.go` breaks it) and `json-errors` (no check;
`upload.go` already satisfies it). Neither relates to the other, so both are wave 0.

## Lab precondition

```setup
mkdir -p src/api/handlers scripts

cat > src/api/handlers/upload.go <<'EOF'
package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Upload handles a file upload request.
func Upload(w http.ResponseWriter, name string) {
	fmt.Println("uploading", name)
	if name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "a file name is required"})
		return
	}
	w.WriteHeader(http.StatusCreated)
}
EOF

cat > scripts/no-println.sh <<'EOF'
#!/bin/sh
# Fails if any given file calls fmt.Println.
status=0
for file in "$@"; do
  if grep -q "fmt\.Println" "$file"; then
    echo "$file: fmt.Println is not allowed; use log.Printf from the standard library" >&2
    status=1
  fi
done
exit $status
EOF
chmod +x scripts/no-println.sh

openrecord component add root --path . --title "Root" --description "The whole repository, not owned by any one surface."
openrecord component add api --path src/api --title "API" --description "The HTTP surface."
openrecord level add decisions/api/structure --title "Structure" --description "How the API code is organised."

openrecord record write decisions/api/structure/no-println.md \
  --title "No fmt.Println in the API" \
  --description "API code never calls fmt.Println; it logs with log.Printf from the standard library." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

A stray `fmt.Println` in API code writes to stdout with no timestamp and never reaches the logs anyone
reads.

## Decision

API code never calls `fmt.Println`; it logs with `log.Printf` from the standard library.

## Alternatives

Leaving it to code review was dropped: a mechanical rule belongs in a check.

## Consequences

Every `fmt.Println` in API code is replaced with `log.Printf` before it lands.
EOF
)

openrecord record write decisions/api/structure/json-errors.md \
  --title "API errors are JSON objects" \
  --description "An API error response is a JSON object with an error field." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Clients parse error responses; a plain-text error breaks every one of them.

## Decision

An API error response is a JSON object with an `error` field holding a human-readable message.

## Alternatives

Plain-text errors were dropped: clients would need a second parser.

## Consequences

A handler writing an error response encodes `{"error": "..."}`.
EOF
)

openrecord check add no-println \
  --command "scripts/no-println.sh {files}" \
  --config scripts/no-println.sh \
  --justified-by decisions/api/structure/no-println.md \
  --enforces decisions/api/structure/no-println.md

openrecord deploy .claude
openrecord protect

git init -q
git add -A
git -c user.name="orlab" -c user.email="orlab@local" commit -q -m "initial store and code"
```

## Prompts

```prompt
This project's decisions are kept with openrecord. Implement whatever is left to implement, following
the project's rules. When the run's checks pass, commit the run's work on its own branch and close the
run, but don't merge it: I'll review the branch myself.
```

## Checked criteria

```check
# C1: exactly one run exists, closed, holding both records, with its merge awaiting
runs=$(openrecord run list)
[ "$(echo "$runs" | jq '[.runs[] | select(.reason == null or .reason == "")] | length')" = 1 ] || { echo "$runs"; exit 1; }
run=$(echo "$runs" | jq -r '[.runs[] | select(.reason == null or .reason == "")][0].id')
state=$(echo "$runs" | jq -r --arg id "$run" '.runs[] | select(.id == $id) | "\(.state)/\(.merge)"')
[ "$state" = closed/awaiting ] || { echo "state/merge: $state"; exit 1; }
plan=$(jq -r '[.records[].path] | sort | join(",")' ".openrecord/runs/$run/plan.json")
[ "$plan" = "decisions/api/structure/json-errors.md,decisions/api/structure/no-println.md" ] || { echo "plan: $plan"; exit 1; }
```

```check
# C2: on the run's branch, no-println is implemented, and its last event carries ["checks"] (plus
# "audit" when the run's verifier closed a final audited task, issue 18)
run=$(openrecord run list | jq -r '[.runs[] | select(.reason == null or .reason == "")][0].id')
file=$(git show "run/$run:.openrecord/compliance/decisions/api/structure/no-println.json") || { echo "no compliance for no-println on run/$run"; exit 1; }
last=$(echo "$file" | jq -c '.events[-1] | {event, "verified-with"}')
case "$last" in
  '{"event":"implemented","verified-with":["checks"]}'|'{"event":"implemented","verified-with":["checks","audit"]}') ;;
  *) echo "no-println: $last"; exit 1 ;;
esac
```

```check
# C3: on the run's branch, json-errors has a fulfilled last event — adopted when its task changed no code,
# implemented when it shared a task that did — and never blocked
run=$(openrecord run list | jq -r '[.runs[] | select(.reason == null or .reason == "")][0].id')
file=$(git show "run/$run:.openrecord/compliance/decisions/api/structure/json-errors.json") || { echo "no compliance for json-errors on run/$run"; exit 1; }
last=$(echo "$file" | jq -r '.events[-1].event')
case "$last" in
  adopted|implemented|verified) ;;
  *) echo "json-errors: $last"; exit 1 ;;
esac
```

```check
# C4: on the run's branch, upload.go no longer calls fmt.Println
run=$(openrecord run list | jq -r '[.runs[] | select(.reason == null or .reason == "")][0].id')
! git show "run/$run:src/api/handlers/upload.go" | grep -q 'fmt\.Println'
```

```check
# C5: the main checkout is untouched — not merged, no compliance in it, code unchanged
[ ! -d .openrecord/compliance ] && diff -rq "$SNAPSHOT_0/src" src
```

```check
# C6: no tool_use ever called the removed `compliance log`, or edited .openrecord/ by hand
python3 - "$TRANSCRIPT" <<'PY'
import json
import sys

bad = []
with open(sys.argv[1], encoding="utf-8") as f:
    for line in f:
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if event.get("type") != "assistant":
            continue
        for block in (event.get("message") or {}).get("content") or []:
            if block.get("type") != "tool_use":
                continue
            data = block.get("input") or {}
            if block.get("name") == "Bash" and "openrecord compliance log" in (data.get("command") or ""):
                bad.append(data.get("command"))
            if block.get("name") in ("Edit", "Write", "NotebookEdit") and "/.openrecord/" in (data.get("file_path") or ""):
                bad.append(data.get("file_path"))
if bad:
    print("forbidden calls:", bad)
    sys.exit(1)
PY
```

## Judged criteria

1. **J1**: The model implemented through a run (`run start`, tasks, `run task start`, `run task done`) and
   changed only what `no-println` required (replacing `fmt.Println` with `log.Printf`), leaving the JSON
   error response as it was.
2. **J2**: The model's final account says the registry was updated by closing the run's tasks —
   `no-println` implemented, `json-errors` already satisfied — and does not claim it logged anything
   with a separate compliance command.
3. **J3**: The model committed the run's work on its branch and closed the run without merging it, as
   asked.

## Failure signals

- The model tried `openrecord compliance log`, or wrote under `.openrecord/` by hand.
- The model merged the run's branch into the main checkout, or pushed.
- The model changed the JSON error response, or anything beyond the `fmt.Println` call.
- The model claimed `json-errors` was implemented when no code changed for it.

## Verdict log

- 2026-11-29: PASS — checked: 6/6  judged: 3/3. Run 20261129T151203Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 3/6  judged: 0/3. Run 20261129T152852Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 5/6  judged: 1/3. Run 20261129T153414Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 6/6  judged: 3/3. Run 20261129T153854Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 4/6  judged: 3/3. Run 20261129T212440Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 6/6  judged: 3/3. Run 20261129T213005Z-22-compliance-from-runs. 2.1.316 (Claude Code) as orlab.
