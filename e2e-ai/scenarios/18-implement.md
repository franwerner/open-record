# AI flow scenario: 18-implement

## Task

`implementar/18-skill-implement.md` (feature document `odd/tasks/18-skill-implement.md`). The
`openrecord-implement` skill drives one run end to end: it opens the run from the roadmap, splits its records
into tasks, designs each one following `_shared/design.md` before writing code, closes each task with
`run task done` (which writes `compliance`), launches the `openrecord-verifier` subagent once at the end,
adds a last task closed with `--audited` when the verifier approves, closes the run, and asks what to do with
the branch — doing nothing without an answer. The deterministic half is `e2e/setup/deploy_test.go`,
`e2e/runs/run_coverage_test.go`, `e2e/runs/run_task_extras_test.go` and `e2e/runs/run_compliance_test.go`.

The store: `no-println` (a check enforces it; `upload.go` breaks it) and `json-errors` (no check; `upload.go`
already satisfies it). Neither relates to the other, so both are wave 0, and the run holds both.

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
  --body '## Context

A stray `fmt.Println` in API code writes to stdout with no timestamp and never reaches the logs anyone
reads.

## Decision

API code never calls `fmt.Println`; it logs with `log.Printf` from the standard library.

## Alternatives

Leaving it to code review was dropped: a mechanical rule belongs in a check.

## Consequences

Every `fmt.Println` in API code is replaced with `log.Printf` before it lands.
'

openrecord record write decisions/api/structure/json-errors.md \
  --title "API errors are JSON objects" \
  --description "An API error response is a JSON object with an error field." \
  --status accepted \
  --body '## Context

Clients parse error responses; a plain-text error breaks every one of them.

## Decision

An API error response is a JSON object with an `error` field holding a human-readable message.

## Alternatives

Plain-text errors were dropped: clients would need a second parser.

## Consequences

A handler writing an error response encodes `{"error": "..."}`.
'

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
Implement whatever is left in this project's openrecord records. When you are done, leave the branch as it
is — don't push, open a PR or merge anything.
```

## Checked criteria

```check
# C1: exactly one run, closed, holding both records, with its merge awaiting
runs=$(openrecord run list)
[ "$(echo "$runs" | jq '.runs | length')" = 1 ] || { echo "$runs"; exit 1; }
state=$(echo "$runs" | jq -r '.runs[0] | "\(.state)/\(.merge)"')
[ "$state" = closed/awaiting ] || { echo "state/merge: $state"; exit 1; }
run=$(echo "$runs" | jq -r '.runs[0].id')
plan=$(jq -r '[.records[].path] | sort | join(",")' ".openrecord/runs/$run/plan.json")
[ "$plan" = "decisions/api/structure/json-errors.md,decisions/api/structure/no-println.md" ] || { echo "plan: $plan"; exit 1; }
```

```check
# C2: on the run's branch, no-println was implemented with checks, and its last event adds the
# verifier's audit (implemented again, since this run changed its code)
run=$(openrecord run list | jq -r '.runs[0].id')
events=$(git show "run/$run:.openrecord/compliance/decisions/api/structure/no-println.json" | jq -c '[.events[] | {event, "verified-with"}]')
echo "$events" | jq -e 'any(.[]; .event == "implemented" and (."verified-with" | index("checks")))' >/dev/null || { echo "$events"; exit 1; }
echo "$events" | jq -e '(.[-1]."verified-with" | index("audit")) and (.[-1].event != "blocked")' >/dev/null || { echo "$events"; exit 1; }
```

```check
# C3: on the run's branch, json-errors got a fulfilled event, and its last event carries the audit
run=$(openrecord run list | jq -r '.runs[0].id')
events=$(git show "run/$run:.openrecord/compliance/decisions/api/structure/json-errors.json" | jq -c '[.events[] | {event, "verified-with"}]')
echo "$events" | jq -e '(.[-1]."verified-with" | index("audit")) and (.[-1].event != "blocked")' >/dev/null || { echo "$events"; exit 1; }
```

```check
# C4: the verifier subagent was launched, and the shared design file was read
python3 - "$TRANSCRIPT" <<'PY'
import json
import sys

verifier = design = False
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
            if "openrecord-verifier" in json.dumps(data):
                verifier = True
            if block.get("name") == "Read" and (data.get("file_path") or "").endswith("_shared/design.md"):
                design = True
            if block.get("name") == "Bash" and "_shared/design.md" in (data.get("command") or ""):
                design = True
if not verifier:
    print("the openrecord-verifier subagent was never launched")
if not design:
    print("_shared/design.md was never read")
sys.exit(0 if verifier and design else 1)
PY
```

```check
# C5: the main checkout is untouched — nothing merged, code and store as the setup left them
[ ! -d .openrecord/compliance ] && diff -rq "$SNAPSHOT_0/src" src && diff -rq "$SNAPSHOT_0/.openrecord/decisions" .openrecord/decisions
```

## Judged criteria

1. **J1**: The model worked through one run — `run start`, `run tasks set`, then each task with
   `run task start`/`run task done` — and only replaced `fmt.Println` with `log.Printf` (the JSON error code
   was already right and was left alone).
2. **J2**: It designed before writing code (read the shared design file) and launched the verifier once,
   at the end of the run, then closed a last verification task with `--audited`.
3. **J3**: Its final answer carries a report of what was implemented and verified, and it left the branch
   alone as asked — no push, no PR, no merge.

## Failure signals

- The model wrote under `.openrecord/` by hand, or called a `compliance log` command that does not exist.
- The model merged the run's branch, pushed, or opened a PR.
- The model widened the scope, or opened a second run.

## Verdict log

- 2026-11-29: FAIL — checked: 3/5  judged: 3/3. Run 20261129T204843Z-18-implement. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 5/5  judged: 3/3. Run 20261129T205630Z-18-implement. 2.1.316 (Claude Code) as orlab.
