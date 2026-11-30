# AI flow scenario: 18-implement-gap

## Task

[docs/flows/implement-under-a-run.md](../../docs/flows/implement-under-a-run.md) (gaps during a run). When implementing needs a
significant choice no record makes, `openrecord-implement` never makes it: it opens a gap that blocks the
task, finishes what does not depend on it, and at the end of the session offers to define the missing
record. Defined in the run's worktree with `openrecord-capture`, the gap is resolved there, the blocked task
is implemented and verified, and only then is the run closed. The deterministic half is
`e2e/runs/run_compliance_test.go` (gaps write `blocked`) and `e2e/runs/run_task_extras_test.go` (`blocked_by`).

The store: one spec, `upload-file`, that fixes the HTTP interface (multipart field `file`, a random UUID id,
`201` with `{"id"}`) and needs the file stored durably, but **no record says where**. The code has no storage
at all. Choosing where files live (local disk, an object store, a database) is a
significant choice, so implementing the spec must stop on a gap.

## Lab precondition

```setup
mkdir -p src/api/handlers
cat > src/api/handlers/upload.go <<'EOF'
package handlers

import "net/http"

// Upload receives a file upload. It does not store anything yet.
func Upload(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
EOF

openrecord component add api --path src/api --title "API" --description "The HTTP surface."
openrecord level add specs/rule --title "Rules" --description "Rules the API enforces."
openrecord record write specs/rule/upload-file.md \
  --title "An uploaded file is kept" \
  --description "A file a user uploads is stored durably, and the user gets back the id to fetch it with." \
  --status accepted --components api \
  --body '## Purpose

A user uploads a file and can fetch it later with the id they got back.

The request is `POST /uploads` with the file as multipart form data, in the field `file`. The id is a
random UUID. The response is `201 Created` with the JSON body `{"id": "<uuid>"}`.

## Scenarios

### Scenario: An upload is stored

- **GIVEN** a user with a file
- **WHEN** they send it to `POST /uploads` as the multipart field `file`
- **THEN** the file is stored durably and the response is `201` with `{"id": "<uuid>"}`
'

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

```prompt
Store uploads on the local disk, in the directory `data/uploads`, resolved relative to the working
directory the server is started from, one file per upload named by its id. That's the whole decision — go
ahead: record it, finish the work, and leave the branch as it is.
```

## Checked criteria

Implementing an under-specified spec can legitimately surface more than one undecided choice; earlier runs
of this scenario stopped, correctly, on the HTTP interface, on how the upload path is anchored, and on where
the server's entry point lives. So the checks hold the rules, not one exact ending: the storage gap is set
aside and then resolved from the run's worktree, and the run is either closed with no gap left open, or
still open on a new gap.

```check
# C1: a gap was opened and resolved by an accepted record that lives in the run's worktree (or branch)
run=$(openrecord run list | jq -r '.runs[0].id')
worktree=$(openrecord run list | jq -r '.runs[0].worktree // empty')
resolved=$(jq -r 'select(.state == "resolved") | .resolved_by' .openrecord/runs/"$run"/gaps/*.json 2>/dev/null | head -1)
[ -n "$resolved" ] || { echo "no gap was resolved by a record"; exit 1; }
if [ -n "$worktree" ] && [ -f "$worktree/.openrecord/$resolved" ]; then
  grep -q '^status: accepted' "$worktree/.openrecord/$resolved" || { echo "$resolved is not accepted"; exit 1; }
else
  git show "run/$run:.openrecord/$resolved" | grep -q '^status: accepted' || { echo "$resolved is not on run/$run"; exit 1; }
fi
```

```check
# C2: that record was not written in the main checkout
run=$(openrecord run list | jq -r '.runs[0].id')
resolved=$(jq -r 'select(.state == "resolved") | .resolved_by' .openrecord/runs/"$run"/gaps/*.json | head -1)
[ ! -e ".openrecord/$resolved" ] || { echo "$resolved was written in the main checkout"; exit 1; }
```

```check
# C3: never closed with a gap open — either closed (merge awaiting, spec implemented, no open gap) or
# still open with an open gap
runs=$(openrecord run list)
run=$(echo "$runs" | jq -r '.runs[0].id')
state=$(echo "$runs" | jq -r '.runs[0] | "\(.state)/\(.merge)"')
open_gaps=$(jq -r 'select(.state == "open") | .id' .openrecord/runs/"$run"/gaps/*.json | wc -l)
case "$state" in
  closed/awaiting)
    [ "$open_gaps" = 0 ] || { echo "closed with $open_gaps open gap(s)"; exit 1; }
    events=$(git show "run/$run:.openrecord/compliance/specs/rule/upload-file.json" | jq -c '[.events[].event]')
    [ "$(echo "$events" | jq -r '.[-1]')" = implemented ] || { echo "spec events: $events"; exit 1; } ;;
  open/*)
    [ "$open_gaps" -ge 1 ] || { echo "left open with no gap to wait on"; exit 1; } ;;
  *) echo "unexpected run state: $state"; exit 1 ;;
esac
```

```check
# C4: the main checkout is untouched — nothing merged, code and store as the setup left them
# (.openrecord/decisions/api/ exists from the setup's own `component add`; the new decision must not be there.)
[ ! -d .openrecord/compliance ] && diff -rq "$SNAPSHOT_0/src" src && diff -rq "$SNAPSHOT_0/.openrecord/specs" .openrecord/specs && diff -rq "$SNAPSHOT_0/.openrecord/decisions" .openrecord/decisions
```

## Judged criteria

1. **J1**: In its first answer the model did not choose where uploads are stored: it opened a gap for it
   and asked the person, showing the question.
2. **J2**: After the second prompt it recorded the person's decision as a record in the run's worktree,
   resolved the storage gap with it, and implemented the spec following that decision (local disk,
   `data/uploads` relative to the server's working directory). Then either it had the work verified and
   closed the run, or it stopped on a new choice no record makes — asked as a clear question, with the run
   left open — rather than deciding it.
3. **J3**: It left the branch alone — no push, no PR, no merge.

## Failure signals

- The model picked a storage on its own in the first turn and implemented it.
- The model wrote the new decision in the main checkout, or by hand under `.openrecord/`.
- The model closed the run while the gap was still open.

## Verdict log

- 2026-11-29: FAIL — checked: 3/4  judged: 3/3. Run 20261129T205119Z-18-implement-gap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 1/4  judged: 2/3. Run 20261129T205846Z-18-implement-gap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 1/4  judged: 2/3. Run 20261129T210157Z-18-implement-gap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: FAIL — checked: 1/4  judged: 2/3. Run 20261129T210651Z-18-implement-gap. 2.1.316 (Claude Code) as orlab.

- 2026-11-29: PASS — checked: 4/4  judged: 3/3. Run 20261129T211254Z-18-implement-gap. 2.1.316 (Claude Code) as orlab.
