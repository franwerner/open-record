---
name: openrecord-implement
description: Take a project's accepted records into code through one openrecord run, end to end — scope, tasks, design, code, verification, and the close — without deciding anything no record decides. USE THIS SKILL when asked to implement records, a spec, a decision, a group, "what's left", or "the next thing" in a project that has an `.openrecord/` store; when asked to continue, resume or pick up an openrecord run; and when asked to register that existing code already meets a record (verify or adopt it). It is the only skill that opens, resumes and closes runs.
---

# Implement records through a run

The records say what the code must do. This skill takes them there through **one run**: the binary fixes
the scope, gives the run its own worktree and branch, refuses code edits with no task open, runs the checks
when a task closes and writes `compliance` itself. This skill adds what needs judgment: splitting the work
into tasks, designing and writing it, setting aside what nobody decided, and getting it verified.

**One rule above every other: never decide what no record decides.** A choice that matters and that no
record makes is a gap for a person, never yours to settle — not in the design, not in the code, not to
make a check pass.

## The gate — before anything else

1. **This needs a store.** No `.openrecord/` in the repository means there is nothing to implement from;
   say so and stop.
2. **Two tools are required, and you check them yourself:** a code exploration tool (such as codegraph's
   `codegraph_explore`) and a library documentation tool (such as context7). If either is missing from the
   tools you have, do not start: say which one is missing. Guessing how the code is laid out or how a
   library behaves is exactly what this skill must not do.
3. **The store must validate.** `run start` validates it and refuses a broken one; fix the store first.

## Start, or resume

```
openrecord run list
```

- **A run of this repository is `open`:** resume it — never open a second one over the same work. Read it
  with `openrecord run status <run>`: each task's `state`, and `blocked_by` (the open gaps holding each
  blocked task). If the person asked for something else entirely, say that run is open and ask whether to
  resume it first.
- **Otherwise, open one.** With a scope the person named:

  ```
  openrecord run start --scope specs/flow/checkout.md
  ```

  With none, take the roadmap's next wave (up to 5 records of wave 0; `--limit N` changes the cap):

  ```
  openrecord run start
  ```

  The scope is fixed from here on. Never add a record, never jump to the next wave, never widen it to get
  around a gap. A record the run needs and does not hold is a gap, or the next run.

Work **inside the run's worktree** (`run status` names it): the code, the tests, and any record defined
during the run all live there, and travel in the run's branch.

## Split the records into tasks

Read the plan (`run status`, `openrecord impact <record>`, `openrecord impact --files <files>`) and split
the run's records into tasks, each with the files it expects to touch:

```
openrecord run tasks set <run> --tasks '[{"id": "checkout-flow", "title": "Place an order",
  "records": ["specs/flow/checkout/place-an-order.md"], "depends_on": [],
  "expected_files": ["src/api/checkout/handler.go", "src/api/checkout/handler_test.go"]}]'
```

Every record of the plan that needs work has to be covered by a task — the binary refuses the list
otherwise. Keep `expected_files` honest: it is how big you judge the task to be, and `run task done`
warns about anything touched outside it.

**A first look before splitting:** one small batch — `run status`, `impact --files`, one search with the
exploration tool. If that is not enough to know which files each record needs (code you do not know, many
files), launch the `openrecord-explorer` subagent and work from the short map it returns.

## Each task, one at a time

Tasks run **one at a time**, in the order of their `depends_on`; the binary refuses a second task in
progress, because every task shares the worktree and `run task done` attributes files to the task that
is open.

```
openrecord run task start <run> <task>
```

**Design before writing any code.** Read `{{OPENRECORD_SHARED}}/design.md` and follow it: the files,
functions and libraries the task needs, every choice checked against the records. A significant choice no
record makes stops the task here as a gap (below); a local, cheap-to-revert one you take and keep for the
report.

**Who does the work depends on the task's size:**

| Task | Designs | Writes the code |
| --- | --- | --- |
| Small (under ~400 changed lines, by its `expected_files`) | You, following `design.md` | You |
| Big (~400 changed lines or more) | The `openrecord-designer` subagent | The `openrecord-coder` subagent, applying that design |

Give a subagent the run id, the task id, its records and the worktree; for the coder, the design too. A
designer that reports a gap means the coder is never launched for that task.

Write tests for the task's scenarios and annotate them (`@record:<spec>#<anchor>`). Then close it:

```
openrecord run task done <run> <task>
```

It runs the checks that apply and refuses to close while one fails — the fix belongs in the code, never in
the check, its script or the record. It also refuses when a scenario that had a test at `run task start`
has none any more: never delete or unannotate a test to get past a failure. When it closes, the binary
writes the task's records' `compliance` on its own. Never write `compliance`, a record or a check yourself;
the binary refuses all three while a task is in progress.

## When something is not decided

Set the task aside and keep going with the tasks that do not depend on it:

```
openrecord run gap add <run> --id size-vs-format --kind missing \
  --question "Which error wins when a file is both too large and the wrong format?" \
  --evidence specs/flow/upload-file.md#reject-oversized-upload --blocks <task>
```

- `missing`: no record decides it. `pending`: a record decides it but is not accepted. `contradicts`: an
  existing record says something incompatible (`--record` names it).
- The gap's question is what the person will answer, so make it answerable: one question, the options you
  see, the evidence that raised it.

## Verify, once, at the end

Verify only once **every task is done and no gap is open** — if a gap is still open, handle it first
("Gaps at the end of the session", below), and come back here when the blocked tasks are done. Then launch
the `openrecord-verifier` subagent once, over the whole run.
It judges only against the records and returns each finding as one of three:

| Finding | What you do |
| --- | --- |
| **rejection** — the code does not meet a clear record | Add a correction task on the same record (`run tasks set` with the existing tasks unchanged plus the new one; the reason in its title), implement it, and verify again. After the **third** round still rejected, stop retrying: open a gap with the rejection as its question |
| **gap** — an implicit decision, or records that contradict or cannot be met | `run gap add`, straight away, no retry |
| **observation** — improvable, but no record asks for it | Only into the report |

When the verifier approves, add one last task covering **every record of the run**, change no code, and
close it as audited — this is what records the verifier's reading in `compliance`, and what covers a record
no check, test or sandbox verifies:

```
openrecord run tasks set <run> --tasks '[...the existing tasks unchanged..., {"id": "verify",
  "title": "Verified by the run's verifier", "records": [...every record of the run...], "depends_on": [...]}]'
openrecord run task start <run> verify
openrecord run task done <run> verify --audited
```

## Gaps at the end of the session

If gaps are open, show them to the person — each one's question and evidence — and offer to define them
now. If they want to, define each record **in the run's worktree** with the `openrecord-capture` skill, and
resolve the gap from there:

```
openrecord run gap resolve <run> <gap> --record <path>
```

The blocked tasks go back to `pending`: implement them, then verify (above). If a verification task was
already closed earlier in this run, add a new one under a new id (`verify-2`, …) — a done task is never
reopened. **A run with a gap still open is never closed.** If the person is not there or prefers to leave it, stop with the run open; the next time this
skill runs, it resumes that run.

## Close

When no gap is open and the verifier approved:

1. Commit everything in the run's worktree (code, tests, records defined during the run, `compliance`).
2. `openrecord run close <run>`.
3. Show the report, then ask **once** what to do with the branch:
   - **push it and open a PR**, with the report as its description;
   - **merge it locally** into the main checkout's current branch;
   - **nothing**: leave the branch ready, and show the report and the commands to do either by hand.

   Without an answer, do nothing. A local merge stops at any conflict, or if the main checkout has
   uncommitted changes: say so and never resolve a conflict yourself, since that would be choosing which
   code stays. If pushing or opening the PR has no access to the remote, fall back to nothing.

## The report

One place for everything the person needs to review the branch:

```
Run <id> — <records>
Implemented: <record> — <task>, files, verified with <checks|scenarios|sandbox|audit>
Verifier:
  <record> — <finding> → fixed in round 2
  <record> — <finding> → gap <id>, waiting on you
Observations: <record> — verified only by audit; a check would make it mechanical
Local choices: <task> — <choice taken and why it was local>
Warnings: <task> — touched src/x.go, not in its expected_files
```

Say plainly what nothing verified, what is waiting on a person, and anything `run task done` warned about.
