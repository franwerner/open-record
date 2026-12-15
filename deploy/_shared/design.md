# Designing a solution and a task

How a solution and a task are designed before any code is written. Designing is a required step: no
code is written for a task until its design exists.

## 1. Find what governs the task

The task's own records are where it starts, never all that governs it: the code it writes must also keep
every other rule that applies to it. Find
what governs it, from the files the task is expected to touch:

```
openrecord impact --files <files> --for-review --context "<the task, in a short paragraph>"
```

`--context` says what changes, what happens today, what will happen, and who uses what changes: the last
is what finds a rule the change could break without touching it. It is all the review knows about the task,
so write it from the code, in plain words, with no plan, record or instructions in it.

It has every record of every component that contains those files, a `root` over the whole repository
included, and of the specs that name them, reviewed against the task by a session that does only that, and
hands over the ones that matter. Run it on its own, with a timeout of 10 minutes: it takes about a minute,
and more on a large store.

Each record comes with a `group` and a `note`, what it changes in the code. They are already reviewed and
yours to read: mark nothing. **Read every one of them in full** — `governs` first, then `related`, which
holds a rule that binds now and then — together with the task's records and their scenarios (an open run's
plan is yours to read). The note says why to read a record; it never replaces it.

If it fails with `reviewer-unavailable`, stop and report what it says: a task is not designed without it.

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
- **Step 1's list is where you look for that record.** Every record of these components was reviewed for it,
  so do not run an `openrecord search` to confirm a gap: it serves the same records again.

## 5. The design

- **Records**: each record the design follows — the task's own and the others step 1 found — and what
  it decides here, so every choice below traces back to one.
- **Files**: each file and what changes in it.
- **Functions/interfaces**: signatures, and the existing code they reuse.
- **Libraries**: each one, with the API confirmed.
- **Tests per scenario**: for each scenario, the test that proves it, with its `@record:` annotation.
- **Local choices**: each choice taken, and why it is cheap to revert.
- **Gaps**: each significant choice no record makes, as the question a person has to answer.
