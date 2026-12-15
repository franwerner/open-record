# Designing a solution and a task

How a solution and a task are designed before any code is written. Designing is a required step: no
code is written for a task until its design exists.

## 1. Find what governs the task

The task's own records are where it starts, never all that governs it: the code it writes must also keep
every other rule that applies to it. Read
`{{OPENRECORD_SHARED}}/search.md` first and follow it to write the task's inputs — one context line and one
`--question` per concern the change touches — then run, on the files the task is expected to touch:

```
openrecord impact --files <files> --for-review --context ... --question ...
```

It hands every record of every component that contains those files, including a `root` over the whole
repository, and of the specs that name them, minus the ones a filter model finds clearly unrelated to the
task: each as its path, title and description, never cut to a top few.

Review the list first, as `{{OPENRECORD_SHARED}}/review.md` says: give every record its verdict from its
title and description — `governs` for a record the change must keep, `unrelated` otherwise — with
`openrecord review mark`, one record per mark and each with its one-line `--reason`, before opening any
record. Only then read, as `{{OPENRECORD_SHARED}}/reading-records.md` says, the task's records and their
scenarios (an open run's plan is yours to read) and every record the review marked `governs`.

A record found this way that is not in the run's plan binds the design like any other: follow it, and a
choice that would contradict it is a gap (step 4).

## 2. List what the change needs

- **Files** to create or change.
- **Functions and interfaces**: what is added or changed, with signatures, and the existing functions
  to reuse instead of writing again.
- **Libraries** the change uses.

## 3. Confirm library APIs

Confirm every library API you use with the documentation tool, against the version the project uses.
Never design from memory. An API that cannot be confirmed is a gap.

## 4. Check every choice against the records

- **A significant choice no record makes** (a library, a data shape, an interface others use, behaviour
  a person would notice): stop and report it as a gap. Nothing gets written for the part it blocks.
- **A local, cheap-to-revert choice** (a name, where a helper lives, an internal structure): take it,
  and list it under "Local choices" so the report shows it.
- A choice a record already makes is not a choice: follow the record.
- **Step 1's reviewed list is where you look for that record.** It already held every record of these
  components that could apply, so do not run an `openrecord search` to confirm a gap: it serves the same
  records again, and each has to be reviewed twice.

## 5. The design

- **Records**: each record the design follows — the task's own and the others step 1 found — and what
  it decides here, so every choice below traces back to one.
- **Files**: each file and what changes in it.
- **Functions/interfaces**: signatures, and the existing code they reuse.
- **Libraries**: each one, with the API confirmed.
- **Tests per scenario**: for each scenario, the test that proves it, with its `@record:` annotation.
- **Local choices**: each choice taken, and why it is cheap to revert.
- **Gaps**: each significant choice no record makes, as the question a person has to answer.
