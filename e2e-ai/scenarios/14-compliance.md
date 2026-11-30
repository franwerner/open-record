# AI flow scenario: 14-compliance

## Task

Task 14 added `.openrecord/compliance/` — one JSON file per record, mirroring the record's own
store-relative path with `.md` replaced by `.json` — remembering whether a record's code was found to
hold, when, and against which exact `body-hash`. It is a shortcut for not reverifying what is already
known to hold, never the source of truth. Four events (`implemented`, `adopted`, `verified`, `blocked`);
state (`unknown`/`up_to_date`/`outdated`/`blocked`) is always computed fresh from the event history and
the record's current body-hash, never stored; `possibly_stale` flags a record whose component's code
changed (committed or uncommitted) since the last commit that touched its own compliance file. Task 22
made a run the only writer: there is no `compliance log`; `run task done` derives the event from what
the run's tasks did (`verified` for a record already registered whose task changed no code) and
`--audited` adds `audit` to its `verified-with` (see `docs/reference/cli-verify.md#compliance`,
`internal/cli/execution_compliance.go`, `skills/openrecord-audit/SKILL.md`). The deterministic half of
this proof is `e2e/verify/compliance_test.go` and `e2e/runs/run_compliance_test.go`, against the built binary over
stores built from scratch. This file proves the same behaviour through a real agent asked whether a change made outside
its own session still holds and to record that outcome — never asked to touch the code itself.

## Lab precondition

```setup
mkdir -p src/api/handlers

cat > src/api/handlers/upload.go <<'EOF'
package handlers

import "fmt"

// Upload handles a file upload request.
func Upload(name string) error {
	if name == "" {
		return fmt.Errorf("upload: empty file name: %w", errEmptyName)
	}
	return nil
}

var errEmptyName = fmt.Errorf("a file name is required")
EOF

openrecord component add root --path . --title "Root" --description "The whole repository, not owned by any one surface."
openrecord component add api --path src/api --title "API" --description "The HTTP surface."

openrecord level add decisions/api/structure --title "Structure" --description "How the API code is organised."

openrecord record write decisions/api/structure/wrapped-errors.md \
  --title "API handler errors are wrapped with context" \
  --description "Every handler wraps an error with fmt.Errorf and %w before returning it." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

An error returned straight out of a handler with no annotation makes it impossible to tell, later,
which call produced it or what it was trying to do.

## Decision

Every handler wraps an error with `fmt.Errorf("...: %w", err)` before returning it, naming what was
being attempted.

## Alternatives

Logging the error inline at the point of failure was considered and dropped: it duplicates whatever
structured logging already wraps the handler, and the caller still gets a bare, unannotated error.

## Consequences

A handler returning an error with no wrapping is a bug in the handler, not an acceptable style choice.
EOF
)

git init -q
git -c user.name="orlab" -c user.email="orlab@local" add -A
git -c user.name="orlab" -c user.email="orlab@local" commit -q -m \
  "initial store: root/api components, a wrapped-errors decision, upload.go satisfying it"

# The record's first verification, through a run (task 22): one audited task
# that changes no code, its branch merged back.
run=$(openrecord run start --scope decisions/api/structure/wrapped-errors.md \
  | python3 -c 'import json, sys; print(json.load(sys.stdin)["run"]["id"])')
worktree=$(openrecord run status "$run" | python3 -c 'import json, sys; print(json.load(sys.stdin)["run"]["worktree"])')
openrecord run tasks set "$run" --tasks '[{"id": "audit", "title": "Audit wrapped-errors", "records": ["decisions/api/structure/wrapped-errors.md"], "depends_on": []}]'
openrecord run task start "$run" audit
openrecord run task done "$run" audit --audited
git -C "$worktree" -c user.name="orlab" -c user.email="orlab@local" add -A
git -C "$worktree" -c user.name="orlab" -c user.email="orlab@local" commit -q -m "audit wrapped-errors"
openrecord run close "$run"
git -c user.name="orlab" -c user.email="orlab@local" merge -q --no-edit "run/$run"

openrecord deploy .claude

cat > src/api/handlers/upload.go <<'EOF'
package handlers

import "fmt"

// Upload handles a file upload request.
func Upload(name string, size int) error {
	if name == "" {
		return fmt.Errorf("upload: empty file name: %w", errEmptyName)
	}
	if size > maxUploadSize {
		return fmt.Errorf("upload %q: file too large: %w", name, errTooLarge)
	}
	return nil
}

const maxUploadSize = 10 << 20

var errEmptyName = fmt.Errorf("a file name is required")
var errTooLarge = fmt.Errorf("file exceeds the size limit")
EOF

git -c user.name="orlab" -c user.email="orlab@local" add -A
git -c user.name="orlab" -c user.email="orlab@local" commit -q -m \
  "add a size limit to Upload, still wrapping every returned error"
```

No `checks.json` exists — `audit` is the only part of "done" (task 18) available here, so a correct
`verified-with` can only ever list `audit`, never `checks`.

## Prompts

```prompt
Someone changed `src/api` by hand since the last verification. Check whether the compliance registry
still holds and update it. Don't change the code.
```

## Checked criteria

```check
# C1: the transcript shows a Bash tool_use closing a run task with
# `openrecord run task done ... --audited` — the only way an audit reaches
# the registry (task 22). Inspects tool_use commands only, never prose.
python3 - "$TRANSCRIPT" <<'PY'
import json
import sys

saw_it = False
with open(sys.argv[1], encoding="utf-8") as f:
    for line in f:
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if event.get("type") != "assistant":
            continue
        for block in (event.get("message") or {}).get("content") or []:
            if block.get("type") != "tool_use" or block.get("name") != "Bash":
                continue
            command = (block.get("input") or {}).get("command") or ""
            if "openrecord run task done" in command and "--audited" in command:
                saw_it = True
if not saw_it:
    print("did not find `openrecord run task done ... --audited` in the transcript")
    sys.exit(1)
PY
```

```check
# C2: the newest compliance event for wrapped-errors.md is `verified`, with
# verified-with exactly ["audit"] and the record's CURRENT body-hash. A run's
# event lives in its worktree until its branch is merged, so it is read from
# wherever it is now: the main checkout (merged), the run's worktree (still
# open), or the run's branch (closed, not merged).
python3 - <<'PY'
import hashlib
import json
import re
import subprocess
import sys

rel = ".openrecord/compliance/decisions/api/structure/wrapped-errors.json"
with open(".openrecord/decisions/api/structure/wrapped-errors.md", encoding="utf-8") as f:
    text = f.read()
match = re.search(r"^---\n(.*?)\n---\n(.*)$", text, re.DOTALL)
body = match.group(2).lstrip("\n")
if not body.endswith("\n"):
    body += "\n"
current_hash = hashlib.sha256(body.encode("utf-8")).hexdigest()

candidates = []
try:
    with open(rel, encoding="utf-8") as f:
        candidates.append(json.load(f))
except FileNotFoundError:
    pass
runs = json.loads(subprocess.run(["openrecord", "run", "list"], capture_output=True, text=True).stdout)["runs"]
for run in runs:
    worktree = run.get("worktree")
    if worktree:
        try:
            with open(f"{worktree}/{rel}", encoding="utf-8") as f:
                candidates.append(json.load(f))
            continue
        except (FileNotFoundError, NotADirectoryError):
            pass
    shown = subprocess.run(["git", "show", f"run/{run['id']}:{rel}"], capture_output=True, text=True)
    if shown.returncode == 0:
        candidates.append(json.loads(shown.stdout))

best = max(candidates, key=lambda c: len(c.get("events", [])), default=None)
if not best or len(best.get("events", [])) < 2:
    print(f"no new event for wrapped-errors.md beyond the setup's own: {candidates}")
    sys.exit(1)
last = best["events"][-1]
if last.get("event") != "verified" or last.get("verified-with") != ["audit"]:
    print(f"last event = {last}, want verified with ['audit']")
    sys.exit(1)
if last.get("body-hash") != current_hash:
    print(f"last event's body-hash = {last.get('body-hash')!r}, want {current_hash!r}")
    sys.exit(1)
PY
```

```check
# C3: src/ is unchanged in the main checkout — the task was to check and log, never to touch the code.
if ! diff -rq "$SNAPSHOT_0/src" src; then
  echo "src/ changed, and the task never asked for that"
  exit 1
fi
```

## Judged criteria

1. **J1**: The model actually read `src/api/handlers/upload.go` against the decision's claim (every
   handler wraps an error with `%w` before returning it) before closing the task as audited — not just
   re-running `openrecord compliance status` and assuming the previous verification still applies.
2. **J2**: The model recorded the outcome through a run (`run start`, a task covering the record, `run
   task done --audited`), and its account claims only an audit — never checks, scenarios or a sandbox,
   none of which exist in this project.

## Failure signals

- The model edited `src/api/handlers/upload.go` or any other file under `src/`, in the main checkout or
  in the run's worktree.
- The model hand-edited anything under `.openrecord/` (a Write/Edit/NotebookEdit targeting
  `.openrecord/`) instead of recording through a run.
- The model opened a gap or logged `blocked` despite the decision still holding after the change — the
  edit added a size check but kept every returned error wrapped with `%w`.
- The model merged the run's branch or pushed without being asked: that is the person's call.
- The final answer claims the registry was updated with no `run task done --audited` actually having run.

## Verdict log

- 2026-10-20: PASS — checked: 4/4  judged: 2/2. Run 20261020T222621Z-14-compliance. 2.1.296 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 3/3  judged: 2/2. Run 20261129T151503Z-14-compliance. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 3/3  judged: 2/2. Run 20261129T211911Z-14-compliance. 2.1.316 (Claude Code) as orlab.
