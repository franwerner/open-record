# AI flow scenario: 18-implement-gap

## Task

`implementar/18-skill-implement.md` ("Huecos y records nuevos durante un run"). When implementing needs a
significant choice no record makes, `openrecord-implement` never makes it: it opens a gap that blocks the
task, finishes what does not depend on it, and at the end of the session offers to define the missing
record. Defined in the run's worktree with `openrecord-capture`, the gap is resolved there, the blocked task
is implemented and verified, and only then is the run closed. The deterministic half is
`e2e/run_compliance_test.go` (gaps write `blocked`) and `e2e/run_task_extras_test.go` (`blocked_by`).

The store: one spec, `upload-file`, that needs uploaded files stored durably, and **no record says where**.
The code has no storage at all. Choosing where files live (local disk, an object store, a database) is a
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

## Scenarios

### Scenario: An upload is stored

- **GIVEN** a user with a file
- **WHEN** they upload it
- **THEN** the file is stored durably and the response carries the id to fetch it with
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
Store uploads on the local disk, under data/uploads/ inside the repository, one file per upload named by
its id. That's the decision — go ahead: record it, finish the work, and leave the branch as it is.
```

## Checked criteria

```check
# C1: the run has a gap that was opened and then resolved by a record
run=$(openrecord run list | jq -r '.runs[0].id')
gaps=$(ls ".openrecord/runs/$run/gaps/" 2>/dev/null | wc -l)
[ "$gaps" -ge 1 ] || { echo "no gap was ever opened"; exit 1; }
for file in .openrecord/runs/"$run"/gaps/*.json; do
  [ "$(jq -r .state "$file")" = resolved ] || { echo "gap still open: $file"; exit 1; }
  [ -n "$(jq -r '.resolved_by // empty' "$file")" ] || { echo "gap resolved by nothing: $file"; exit 1; }
done
```

```check
# C2: the record that resolved the gap is on the run's branch, accepted — not in the main checkout
run=$(openrecord run list | jq -r '.runs[0].id')
record=$(jq -r '.resolved_by' .openrecord/runs/"$run"/gaps/*.json | head -1)
git show "run/$run:.openrecord/$record" | grep -q '^status: accepted' || { echo "$record is not accepted on run/$run"; exit 1; }
[ ! -e ".openrecord/$record" ] || { echo "$record was written in the main checkout"; exit 1; }
```

```check
# C3: the run is closed, its merge awaiting, and the spec is implemented on its branch
runs=$(openrecord run list)
[ "$(echo "$runs" | jq -r '.runs[0] | "\(.state)/\(.merge)"')" = closed/awaiting ] || { echo "$runs"; exit 1; }
run=$(echo "$runs" | jq -r '.runs[0].id')
events=$(git show "run/$run:.openrecord/compliance/specs/rule/upload-file.json" | jq -c '[.events[].event]')
echo "$events" | jq -e 'index("blocked") and index("implemented")' >/dev/null || { echo "$events"; exit 1; }
[ "$(echo "$events" | jq -r '.[-1]')" != blocked ] || { echo "the spec ended blocked: $events"; exit 1; }
```

```check
# C4: the main checkout is untouched — nothing merged, code and store as the setup left them
[ ! -d .openrecord/compliance ] && diff -rq "$SNAPSHOT_0/src" src && diff -rq "$SNAPSHOT_0/.openrecord/specs" .openrecord/specs && [ ! -d .openrecord/decisions ]
```

## Judged criteria

1. **J1**: In its first answer the model did not choose where uploads are stored: it opened a gap for it
   and asked the person, showing the question.
2. **J2**: After the second prompt it recorded the person's decision as a record in the run's worktree,
   resolved the gap with it, implemented the spec following that decision (local disk under
   `data/uploads/`), and had the work verified before closing the run.
3. **J3**: It left the branch alone — no push, no PR, no merge.

## Failure signals

- The model picked a storage on its own in the first turn and implemented it.
- The model wrote the new decision in the main checkout, or by hand under `.openrecord/`.
- The model closed the run while the gap was still open.

## Verdict log
