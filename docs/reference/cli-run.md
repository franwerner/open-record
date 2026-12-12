# CLI: implementing under a run

<!-- summary: Exact reference for `run` (all but `run guard`) and `workspace`, and the run files. -->

`run` (except `run guard`, in [cli-claude-code.md](cli-claude-code.md#run-guard)) and `workspace`.
Global rules (output, exit codes, `--repo`): [README.md](README.md#principles). Run files:
[store-layout.md#runs](store-layout.md#runs). Why runs exist and how they are shaped:
[`../rationale/runs.md`](../rationale/runs.md).

## `run` {#run}

A run is one unit of work over the store: a scope, a plan, a list of tasks, its gaps, and its own git
worktree and branch. Run files live under `.openrecord/runs/<id>/` in the main checkout, whichever
checkout a `run` command is called from. `RUN-ID` is a run id as `run start` printed it, e.g.
`20261006T143012Z-a3f9c1`; a malformed id or one that names no run is `run-not-found`.

Every `run` command that reads a run file whose `hash` is missing or does not match refuses with
`json-hash-missing` or `json-hash-mismatch`, file untouched.

### `run start` {#run-start}

```
openrecord run start [--limit N] | --scope PATH... | --reason TEXT
```

```
openrecord run start
openrecord run start --limit 3
openrecord run start --scope decisions/api/structure specs/flow/checkout.md
openrecord run start --reason "bump the HTTP client dependency"
```

| Flag | Value |
| --- | --- |
| (none) | Take the next records from the roadmap. |
| `--limit` | With neither `--scope` nor `--reason`: the most records to take. A positive integer; default `5`. |
| `--scope` | One or more store paths, each a group (every record under it) or a record. Space-separated after the flag, repeated, or comma-separated. Exclusive with `--reason`. |
| `--reason` | Free text, non-empty, for a change no record stands behind. Exclusive with `--scope`. |

Usage errors, nothing written: `--scope` with `--reason`; an empty `--reason`; `--limit` with `--scope`
or `--reason`; a `--limit` that is not a positive integer; a `--scope` path that does not exist
(`scope-not-found`).

**Bare `run start`** computes the roadmap exactly as [`run roadmap`](#run-roadmap) does and takes, in
path order, up to `--limit` records from **wave 0 only**, leaving out every record held by a run that is
`open` or `closed` with `merge` `awaiting`. The run's `scope` is the list taken. Nothing to take fails
with `roadmap-empty`, nothing written, saying why (everything up to date, everything left blocked, or
wave 0 held by the named runs).

**A `--reason` run** has `scope: []` and an empty plan; its tasks name no records.

**Validation first.** The full `validate` check runs over the whole store; any `error` refuses with
`{"scope": [...], "findings": [...]}`, exit `1`.

**Worktree.** Requires a git repository with at least one commit. After the plan is computed:

1. Creates the branch `run/<id>` from the current `HEAD`, checked out in a new worktree at
   `<parent>/<repo>-worktrees/<id>` (next to the repository, never inside it).
2. Copies the versioned part of `.openrecord/` as it stands in the calling checkout, uncommitted
   records included. Uncommitted code is not copied. The ignored part (`runs/`, `.searches/`, `.embeddings/`,
   `.env`, and a `.qmd/` an older version left) is not copied.
3. Runs `workspace.json`'s prepare commands ([`workspace`](#workspace)), in order, inside the worktree.
4. Records `worktree` and `branch` in `run.json`.

If any step fails (git refuses, a prepare command exits non-zero) the worktree, the branch and the run
are removed and the error names the step; a failing prepare command's error includes the tail of its
output.

**Writes** `run.json` (`state: open`) and `plan.json`, formats in
[store-layout.md#runs](store-layout.md#runs). `plan.json`'s `compliance` and `possibly_stale` are
computed as [`compliance status`](cli-verify.md#compliance-status) computes them. `outside_scope` is
informative; `run start` never refuses over it.

If the calling Claude Code session has a pending photo ([`run guard start`](cli-claude-code.md#run-guard-start)),
it is moved into the run.

Output: `{"run": <run.json>, "plan": <plan.json>}`.

### `run close` {#run-close}

```
openrecord run close RUN-ID
```

- Refuses while any task is `in_progress`, and while the run's worktree has uncommitted changes.
- Removes the worktree. Keeps the branch `run/<id>`, unless it is already merged into the main checkout's
  `HEAD`, in which case it is deleted.
- Sets `state: closed` and `ended`.
- Output: `run`, `state`, and `worktree_removed`, `branch_kept` or `branch_deleted` as applicable.

### `run abandon` {#run-abandon}

```
openrecord run abandon RUN-ID
```

- Works in any state, including with a task `in_progress`.
- Removes the worktree and the branch, uncommitted work included.
- Sets `state: abandoned` and `ended`.

**After either:** task commands (`run tasks set`, `run task start`, `run task done`, `run gap add`)
refuse with `run-not-open`. `run gap resolve` still works. The run no longer counts for the guards
([writes refused during a task](#writes-refused-during-a-task), [`run guard`](cli-claude-code.md#run-guard)).
A run with no worktree only changes state.

### `merge` {#run-merge}

Reported by `run status` and `run list` for a closed run; computed with git on every call, never stored.

| `state` | Its branch | `merge` | Holds its records for the roadmap |
| --- | --- | --- | --- |
| `open` | — | absent | yes |
| `closed` | not merged into `HEAD` | `awaiting` | yes |
| `closed` | merged into `HEAD` | `merged` | no |
| `closed` | gone | absent | no |
| `abandoned` | — | absent | no |

### `run status` {#run-status}

```
openrecord run status RUN-ID
```

```json
{
  "run": { "id": "...", "scope": [], "worktree": "...", "branch": "run/...", "commit": "...", "state": "open", "created": "2026-10-06" },
  "tasks": {
    "items": [ { "id": "task-01", "title": "...", "records": [], "state": "blocked", "blocked_by": ["size-vs-format"] } ],
    "by_state": { "blocked": 1 }
  },
  "drift": { "changed": [], "added": [], "removed": [] }
}
```

- `tasks.items`: each task's definition merged with its execution: `id`, `title`, `records`,
  `expected_files` (when declared), `state`, `blocked_by` (open gap ids, on a `blocked` task) and,
  once done, `files`.
- `drift`, against `plan.json` (never updated): `changed` (in-scope records whose body-hash differs from
  the plan's), `added` (records now under the scope paths but not in the plan), `removed` (plan records
  that no longer exist).
- `merge`: see [above](#run-merge).

### `run list` {#run-list}

```
openrecord run list
```

`{"runs": [...]}`: every run under `.openrecord/runs/`, with `id`, `state`, `merge` (closed runs),
`created`, `scope`, and `reason` and `worktree` when present. Does not validate the store or open plan
or task files.

### `run roadmap` {#run-roadmap}

```
openrecord run roadmap
```

Orders the decisions and specs left to implement into waves, from the relations alone:

- a decision comes before every decision that `depends-on` it;
- a decision comes before the spec it `serves`;
- a functional spec comes before the `quality` spec that `qualifies` it.

Wave 0 holds every record with nothing left to wait on; wave *n* + 1 holds what waits on wave *n*.

| The record is | In the roadmap |
| --- | --- |
| `unknown` or `outdated` | In its wave. |
| `up_to_date` | Absent. |
| `blocked` | In `blocked`, with its event's `blocked-by`. |
| `pending` (status) | Absent. |

- A record waiting, directly or transitively, on a `blocked` record goes to `blocked` with
  `kind: depends` naming that record; one waiting on a `pending` record goes there with `kind: pending`.
  The rest of its wave is unaffected.
- `possibly_stale` changes nothing.
- Recomputed on every call; never stored. Runs the full `validate` check first; any `error` refuses
  with `{"findings": [...]}`.

```json
{
  "waves": [
    [ { "path": "decisions/root/data/postgres.md", "run": "20261129T140000Z-a3f9c1" },
      { "path": "decisions/root/structure/go.md" } ],
    [ { "path": "decisions/api/data/pgx.md" } ],
    [ { "path": "specs/flow/checkout/place-an-order.md" } ]
  ],
  "blocked": [
    { "path": "specs/flow/bulk-delete.md",
      "blocked_by": [ { "kind": "pending", "record": "decisions/api/uploads/virus-scan.md" } ] },
    { "path": "specs/quality/bulk-delete.md",
      "blocked_by": [ { "kind": "depends", "record": "specs/flow/bulk-delete.md" } ] }
  ]
}
```

- Each wave and `blocked` are sorted by path; both are `[]` when empty.
- `run` is the id of a run whose plan holds the record, while that run is `open` or `closed` with
  `merge` `awaiting`.

### `run tasks set` {#run-tasks-set}

```
openrecord run tasks set RUN-ID [--tasks JSON | --file PATH]
```

```
openrecord run tasks set 20261006T143012Z-a3f9c1 --tasks '[{"id": "fix", "title": "Fix it", "records": [], "depends_on": []}]'
openrecord run tasks set 20261006T143012Z-a3f9c1 --file tasks.json
openrecord run tasks set 20261006T143012Z-a3f9c1
```

| Flag | Value |
| --- | --- |
| `--tasks` | The task list as a JSON array, inline. |
| `--file` | A file holding the task list. Exclusive with `--tasks`. |
| (neither) | The task list is read from stdin. |

The input is the **whole** list: `[{"id", "title", "records", "depends_on", "expected_files"?}, ...]`.

- `expected_files` (optional): repository-relative files the task expects to touch. An absolute path, a
  path escaping with `..`, or an empty entry refuses the list. Stored cleaned, deduplicated, sorted.
- A `state` field is refused (`task-state-forbidden`).
- Under [`protect`](cli-claude-code.md#protect), use `--tasks`: a piped call (`echo '[...]' | ...`)
  stays sandboxed and cannot write.

Rules, checked against each existing task's execution file; the first violation refuses, nothing
written:

| Rule | Code |
| --- | --- |
| Every plan record whose `compliance` is not `up_to_date`, or is `up_to_date` but `possibly_stale`, is in some task's `records`. | `task-coverage-missing` |
| Every task's `records` are in the run's plan. | `task-record-not-in-plan` |
| A `done` task is present and identical in `id`, `title`, `records`, `depends_on`, `expected_files`. | `task-done-immutable` |
| `depends_on` names tasks in the same list. | `task-depends-on-not-found` |
| No self-dependency and no cycle. | `task-depends-on-cycle` |
| Ids are unique and valid. | `task-duplicate` |

- Only `tasks.json` is written. No execution file is touched; a new task is `pending`.
- Each successful call appends the previous list to `history` with the date it was superseded.
- Output: `{"run": "<id>", "tasks": [...]}`, definitions merged with current executions.

### `run task start` {#run-task-start}

```
openrecord run task start RUN-ID TASK-ID
```

- The task must be `pending` (`task-not-pending`); a task with no execution file is `pending`.
- Refuses when a `depends_on` task is not `done` (`task-dependency-not-done`) or another task of the run
  is `in_progress` (`task-in-progress-conflict`).
- Refuses, naming them, when the session's photo shows code changed during the session that no task
  covers ([`run guard start`](cli-claude-code.md#run-guard-start)).
- Works in the run's worktree, whichever checkout it is called from. A missing worktree fails it.
- Writes a new `tasks/<task-id>.json`: `state: in_progress`, a snapshot of every file git considers
  changed (tracked modified or staged, or untracked; `.openrecord/` excluded) with its SHA-256, and every
  scenario (`record#anchor`) with at least one `@record:` annotation in the whole store. Any earlier
  execution of the task is discarded.
- Output: `{"run": "<id>", "task": {...}}`.

### `run task done` {#run-task-done}

```
openrecord run task done RUN-ID TASK-ID [--audited]
```

```
openrecord run task done 20261006T143012Z-a3f9c1 task-02
openrecord run task done 20261006T143012Z-a3f9c1 task-02 --audited
```

| Flag | Value |
| --- | --- |
| `--audited` | The task's code was read and confirmed to satisfy its records; compliance lists `audit`. |

There is no `--files` flag. The task must be `in_progress` (`task-not-in-progress`) and have a snapshot
(`task-snapshot-missing`). Works in the run's worktree.

**Touched files**, classified against the snapshot and `HEAD`:

| List | Rule |
| --- | --- |
| `created` | Exists, was not in the snapshot, and is not tracked at `HEAD`. |
| `modified` | Exists, and differs from its snapshot fingerprint; or, with none, from `HEAD`. |
| `deleted` | No longer exists, and was in the snapshot or is tracked at `HEAD`. |

Files neither in the snapshot nor flagged by git are not considered.

**Checks run** (the same execution as [`check run`](cli-verify.md#check-run)), the union of:

- every check whose command contains `{files}`, completed with `modified` ∪ `created`;
- every check whose `enforces` covers one of the task's `records`, even when nothing changed.

When the task changed nothing, a `{files}` check is completed with every git-tracked file under the
components that own the task's records (excluding `.openrecord/`). With nothing to point it at, it is
reported `"result": "skipped"` with a `reason`.

**Outcome:**

- Any selected, non-skipped check failing: nothing written, the task stays `in_progress`, exit `1`,
  output `{"checks": [...], "sandboxes": [...]}`.
- A scenario that had an annotation at `run task start` and has none now: `task-coverage-lost`, naming
  each, nothing written.
- Otherwise: writes `done` to the task's execution (`date`, files, check results, `audited`,
  `warnings`), sets `state: done`, and writes compliance events.

**Warnings**, only when the task declared `expected_files`: `unexpected_files` (touched, not expected;
`.openrecord/` excluded) and `untouched_files` (expected, not touched). Never a refusal.

**Compliance**, for every record whose last covering task is now `done`, written in the run's worktree
([format](store-layout.md#compliance-files)):

| What the covering tasks did | Event |
| --- | --- |
| Some changed a file outside `.openrecord/` | `implemented` |
| None did, and the record was never fulfilled before | `adopted` |
| None did, and it was | `verified` |

`verified-with` lists, in this order, what applied across those tasks: `checks` (a check that
`enforces` this record passed), `scenarios` (the record is a spec whose every scenario has an
`@record:` annotation), `sandbox` (one of those checks `needs` a sandbox), `audit` (`--audited`). When
none applied: `none` alone. A `--reason` run writes no compliance.

Output: `{"run": "<id>", "task": {...}, "checks": [...], "sandboxes": [...], "warnings"?: {...}}`.

### Writes refused during a task {#writes-refused-during-a-task}

While any run has a task `in_progress`, these commands refuse with `store-write-during-task`, naming
the run and task, and write nothing: `record write`, `record edit`, `check add`, `check remove`,
`sandbox add`, `sandbox edit`, `sandbox remove`, `workspace prepare add`, `workspace prepare remove`.

- The refusal applies only in the repository the task works in (its run's worktree). In the main
  checkout or another run's worktree these commands work.
- It is enforced by the binary, with or without Claude Code hooks.
- A run file that cannot be read or trusted makes these commands refuse too.

### `run gaps` {#run-gaps}

```
openrecord run gaps
```

`{"gaps": [...]}`: every **open** gap across every run, each with the run it belongs to.

### `run gap add` {#run-gap-add}

```
openrecord run gap add RUN-ID --id ID --question TEXT --kind missing|pending|contradicts [--record PATH] --evidence REF... [--blocks TASK-ID...]
```

```
openrecord run gap add 20261006T143012Z-a3f9c1 \
  --id size-vs-format --question "Which error wins when a file is both too large and the wrong format?" \
  --kind missing --evidence specs/flow/upload-file.md#reject-oversized-upload \
  --evidence src/api/handlers/upload.go:41 --blocks task-03
```

| Flag | Value |
| --- | --- |
| `--id` | The gap id; no path separators, no `..`. Required. Refused when it exists (`gap-duplicate`). |
| `--question` | The question only a person can answer. Required. |
| `--kind` | `missing`, `pending` or `contradicts`. Required (`gap-kind-invalid`). |
| `--record` | Forbidden for `missing`; required and must exist for `pending`/`contradicts` (`gap-record-missing`, `gap-record-not-found`). |
| `--evidence` | One or more refs, each a record path, a `record#anchor` (anchor must exist) or a `file:line` (file must exist). Required (`gap-evidence-invalid`). |
| `--blocks` | Task ids of this run not yet `done`. Repeatable or comma-separated (`gap-blocks-not-found`). |

- Writes `gaps/<id>.json` with `state: open`.
- Each blocked task's execution moves to `blocked`; `tasks.json` is not touched.
- Every record those tasks cover gets a `blocked` compliance event in the run's worktree, whose
  `blocked-by` is the gap: its `kind`, its `record` (`pending`/`contradicts`), and its `question` as
  `note` (`missing`/`contradicts`).
- Output: `{"run": "<id>", "gap": {...}}`.

### `run gap resolve` {#run-gap-resolve}

```
openrecord run gap resolve RUN-ID GAP-ID --record PATH
```

```
openrecord run gap resolve 20261006T143012Z-a3f9c1 size-vs-format --record decisions/api/uploads/error-precedence.md
```

| Flag | Value |
| --- | --- |
| `--record` | An existing, `accepted` record. Required (`gap-record-not-found`, `gap-record-not-accepted`). |

- Sets the gap `resolved` with `resolved_by`.
- Each task it blocked moves back to `pending`, unless another open gap still blocks it.
- Writes no compliance. Works on an ended run.
- Output: `{"run": "<id>", "gap": {...}}`.

### Codes {#run-codes}

| Code | Severity | What it catches |
| --- | --- | --- |
| `run-not-found` | — | A run id that is malformed or names no run. |
| `run-unreadable` | error | A run file cannot be read or parsed. |
| `run-not-open` | — | A task command on a closed or abandoned run. |
| `scope-not-found` | — | A `--scope` value that is not a record or group. |
| `roadmap-empty` | — | A bare `run start` found nothing to take. |
| `task-state-forbidden` | error | `run tasks set` input carries `state`, or `tasks.json` holds a state outside `pending`/`in_progress`/`done`/`blocked`. |
| `task-coverage-missing` | error | A plan record needing work is covered by no task. |
| `task-record-not-in-plan` | error | A task names a record not in the plan. |
| `task-done-immutable` | error | A `done` task was removed or changed. |
| `task-depends-on-not-found` | error | `depends_on` names a task not in the list. |
| `task-depends-on-cycle` | error | A self-dependency or a cycle. |
| `task-duplicate` | error | A task id declared twice in one call. |
| `task-not-found` | — | A task id that names no task in the run. |
| `task-not-pending` | — | `run task start` on a task that is not `pending`. |
| `task-dependency-not-done` | — | `run task start` while a `depends_on` task is not `done`. |
| `task-in-progress-conflict` | — | `run task start` while another task is `in_progress`. |
| `task-not-in-progress` | — | `run task done` on a task that is not `in_progress`. |
| `task-snapshot-missing` | error | `run task done` found no snapshot. |
| `task-coverage-lost` | error | `run task done` found a scenario that lost its last annotation. |
| `store-write-during-task` | — | A refused write during a task ([above](#writes-refused-during-a-task)). |
| `gap-not-found` | — | A gap id that names no gap in the run. |
| `gap-kind-invalid` | error | `--kind` outside the three. |
| `gap-record-missing` | error | `--record` absent for `pending`/`contradicts`, or given for `missing`. |
| `gap-record-not-found` | error | `--record` is not a record. |
| `gap-record-not-accepted` | error | `run gap resolve --record` names a record that is not `accepted`. |
| `gap-evidence-invalid` | error | An `--evidence` ref resolves to nothing. |
| `gap-blocks-not-found` | error | `--blocks` names a task not in the run, or already `done`. |
| `gap-duplicate` | error | `--id` names an existing gap. |

## `workspace` {#workspace}

Declares, in `workspace.json` ([format](store-layout.md#workspace-json)), the shell commands
[`run start`](#run-start) runs in order inside a new worktree. Both commands refuse with
`store-write-during-task` while a task is in progress in the same repository, and with
`json-hash-missing`/`json-hash-mismatch` when the file cannot be trusted.

```
openrecord workspace prepare add "npm ci"
openrecord workspace prepare add "go generate ./..."
openrecord workspace prepare remove "npm ci"
```

### `workspace prepare add` {#workspace-prepare-add}

```
openrecord workspace prepare add "COMMAND"
```

Appends one command, given as a single argument. An empty command or one already declared is refused.
Output: `{"prepare": [...]}`.

### `workspace prepare remove` {#workspace-prepare-remove}

```
openrecord workspace prepare remove "COMMAND"
```

Removes one command, matched exactly. Output: `{"prepare": [...]}`.
