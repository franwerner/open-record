# Implement under a run

<!-- summary: Changing code in a protected project through a run: scope, plan, tasks, gaps and closing it. -->

You are in this flow whenever code changes in a protected project. Every change goes through a run —
implementing records, re-checking that existing code still satisfies them, or a change no record stands
behind, such as a typo or a dependency bump. A run is a unit of work, not a session: one scope, one
plan, one set of tasks, one branch and eventually one pull request, and it can span several sessions.
The `openrecord-implement` skill drives a run end to end with openrecord's own subagents; openrecord
itself keeps the run's state, runs the checks, and records what each finished record earned.

## Flow

```mermaid
flowchart TD
    RM["run roadmap: what is left, in waves"] --> RS["run start: next records, a chosen scope, or a reason"]
    RS --> WT["A worktree and a branch of its own, the store copied in, preparation commands run"]
    WT --> PL["The plan: every record in scope and its compliance state"]
    PL --> TS["run tasks set: the task list, covering every record that needs work"]
    TS --> TST["run task start: one task at a time"]
    TST --> DES["Design the task: impact --files for review and a search over the whole store, both reviewed; each choice names its record"]
    DES --> CODE["Change the code in the run's worktree"]
    CODE --> Q{"A question only a person can answer?"}
    Q --> |"Yes"| GA["run gap add: the task is blocked"]
    GA --> GR["A person writes or accepts the record, then run gap resolve"]
    GR --> TST
    Q --> |"No"| TD["run task done: openrecord runs the checks"]
    TD --> |"A check fails"| CODE
    TD --> |"All pass"| CMP["Compliance written for every record the task finished"]
    CMP --> MORE{"More tasks?"}
    MORE --> |"Yes"| TST
    MORE --> |"No"| CL["run close: worktree removed, branch kept for the pull request"]
    CL --> MG["Branch merged: the run's compliance counts"]
```

```mermaid
stateDiagram-v2
    [*] --> pending: run tasks set
    pending --> in_progress: run task start
    in_progress --> done: run task done, every check passed
    in_progress --> in_progress: run task done, a check failed
    in_progress --> blocked: run gap add
    pending --> blocked: run gap add
    blocked --> pending: run gap resolve, no other open gap
    done --> [*]
```

```mermaid
stateDiagram-v2
    state "closed, merge awaiting" as awaiting
    state "closed, merge merged" as merged
    [*] --> open: run start
    open --> awaiting: run close, branch not merged yet
    open --> merged: run close, branch already merged
    awaiting --> merged: the branch is merged
    open --> abandoned: run abandon
    merged --> [*]
    abandoned --> [*]
```

### 1. See what is left (`run roadmap`)

The roadmap lists every accepted decision and spec whose code is not known to satisfy it yet, ordered
only by the relations the store declares: a decision before the decisions that depend on it, a
decision before the spec it serves, a spec before the quality spec that qualifies it. Records with
nothing left to wait on form wave 0; the next wave waits on the one before. A blocked record stands
aside with what blocks it, and so does everything waiting on it — the rest of its wave carries on.
Records already done, and `pending` records nobody has settled, are absent. Records another run already
holds are marked with that run. It is recomputed on every call. Exact syntax:
[`run roadmap`](../reference/cli-run.md#run-roadmap).

### 2. Start a run (`run start`)

A run starts in one of three ways:

- **Bare** — it takes the next records from wave 0 of the roadmap, a handful at a time, leaving out
  anything another open run (or a closed one still awaiting merge) holds. Waves are never mixed: a
  mistake in one record should not be dragged into something that waits on it. If nothing is left to
  take, it says why.
- **Over a scope** — the records, or whole levels, you name.
- **For a reason** — a change no record stands behind. Its plan is empty and its tasks name no records.

openrecord first checks the whole store is valid — a plan built on an invalid store is not
trustworthy — then gives the run its own git worktree next to the repository, on a branch of its own
from the current commit, so two runs, or a run and the person, never edit the same files. The store is
copied in as it stands, uncommitted records included, since those are what the run implements;
uncommitted code is not, since that is the person's own work in progress. The project's preparation
commands run inside the new worktree. If any step fails, the worktree, the branch and the run are all
removed again: a failed start leaves nothing behind.

The plan lists every record in scope with its compliance state, whether its code may have changed since
it was last checked, the checks that verify it and its scenarios — plus, for information only, records
outside the scope that an in-scope record rests on and that are not known to be up to date. Exact
syntax: [`run start`](../reference/cli-run.md#run-start).

### 3. Plan the tasks (`run tasks set`)

The task list is proposed whole: each task has a title, the records it covers, the tasks it depends on,
and optionally the files it expects to touch. openrecord refuses the list unless every record needing
work is covered, every task covers only records in the plan, dependencies exist and form no cycle, and
every task already done is still there, unchanged. A proposal cannot mark anything done — planning and
finishing are different acts. Replanning replaces the list and keeps the previous version in its
history. Exact syntax: [`run tasks set`](../reference/cli-run.md#run-tasks-set).

### 4. Work one task at a time (`run task start`)

Tasks in one run go in series: they share the run's worktree. Starting a task requires its dependencies
to be done and no other task of the run in progress. openrecord takes a snapshot of every file already
changed at that moment, so it can later tell what this task touched without being told, and notes which
scenarios have tests pointing at them. It also refuses to start if the session changed code that no
task covers, since the snapshot would otherwise hide those changes. Exact syntax:
[`run task start`](../reference/cli-run.md#run-task-start).

Before any code, the task is designed: what governs it is gathered twice with the same inputs — one
context line, one question per concern the change touches: `impact --files` for review on the files it
will touch, which hands every record of every component containing them (a root included) minus what a
filter model finds clearly unrelated to the task, with nothing ranked away, and `search` over the whole
store, which finds a rule filed under any other component. Both are stored and reviewed, only what the reviews mark as governing is read, and every
choice of the design names the record it follows. A significant choice no record makes
is a gap (step 5). The agent then changes code **in the run's worktree**. Whichever checkout a task
command is run from, it works on that worktree.

While a task is in progress, the store and the checks are frozen in that worktree: writing or editing a
record, adding or removing a check or a sandbox, and changing the workspace preparation commands are all
refused there. A task implements what the records say and is judged by the checks already declared; a
failing check is fixed in the code, never loosened.

### 5. Raise a gap when only a person can answer (`run gap add`, `run gap resolve`)

When the task needs a decision nobody made, or finds a record that is pending or contradicted, the
agent does not decide for itself. It raises a gap: a question, its kind (missing, pending or
contradicts), the evidence that raised it, and the tasks it blocks. Those tasks become blocked, and their
records are recorded as blocked in compliance. `run gaps` lists every open gap across every run.

A person answers in the main checkout — writing or accepting the record the question needed — and
resolves the gap by naming that accepted record. Each task it blocked goes back to pending, unless
another open gap still blocks it. Exact syntax: [`run gap add`](../reference/cli-run.md#run-gap-add),
[`run gaps`](../reference/cli-run.md#run-gaps),
[`run gap resolve`](../reference/cli-run.md#run-gap-resolve).

### 6. Finish the task (`run task done`)

The caller never says which files changed: openrecord works it out against the task's snapshot, as
created, modified and deleted files. It then runs the checks that apply — every check that works on
changed files, over the files this task created or modified, and every check that enforces one of the
task's records, even when nothing changed. A task that changed nothing is a verification: the checks
run over the files the task's records govern instead.

- **A check fails** — nothing is written; the task stays in progress against the same snapshot, so the
  fix and the retry compare against the same starting point.
- **A scenario lost its last test** — refused. Dropping a failing test is the easiest way to make
  checks pass and the one a check never sees.
- **Every check passes** — the task is done. Files outside what the task said it would touch are
  reported as a warning, never a refusal.

When the last task covering a record is done, openrecord writes that record's compliance in the run's
worktree, choosing the event from what happened: **implemented** if a covering task changed code,
**adopted** if the code already satisfied a record never checked before, **verified** if it was
re-checked and still holds. Each event says what verified it — enforcing checks, tested scenarios, a
sandbox, an audit someone confirmed while closing the task — or that nothing did. Exact syntax:
[`run task done`](../reference/cli-run.md#run-task-done).

### 7. Follow and end the run (`run status`, `run list`, `run close`, `run abandon`)

`run status` shows a run's tasks, their states and what blocks them, and its drift — records changed,
added or removed since the plan was computed. It never updates the plan: whether to keep going against
a moved plan or start a new run is a person's call. `run list` finds the runs. Exact syntax:
[`run status`](../reference/cli-run.md#run-status), [`run list`](../reference/cli-run.md#run-list).

A run ends one of two ways, and nobody removes its worktree by hand:

- **`run close`** ends a finished run. It refuses while a task is in progress or the worktree has
  uncommitted changes, then removes the worktree and keeps the branch for the pull request (or deletes
  it, if it is already merged).
- **`run abandon`** discards a run in any state, worktree, branch, uncommitted work and all. It is also
  the way out of a run left with a task in progress for good.

The run's compliance travels on its branch, in its commit and pull request. Until that branch is merged,
a closed run is **awaiting** merge and still holds its records; once merged, its compliance is on the
main branch and the records leave the roadmap. Exact syntax:
[`run close`](../reference/cli-run.md#run-close), [`run abandon`](../reference/cli-run.md#run-abandon).

## Related

- Before: [Find what governs a change](find-what-governs-a-change.md).
- Enforced by: [Guard a session](guard-a-session.md).
- Gaps are answered through: [Write a record](write-a-record.md).
- The checks and compliance it writes: [Check a record is still true](check-a-record-is-still-true.md).
- Why: [Runs](../rationale/runs.md), [Compliance is computed](../rationale/compliance-is-computed.md),
  [Checks and sandbox registries](../rationale/checks-and-sandbox-registries.md).
- Exact data: [Run commands](../reference/cli-run.md), [Store layout](../reference/store-layout.md).
