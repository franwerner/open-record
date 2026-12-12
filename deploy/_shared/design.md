# Designing a solution and a task

How a solution and a task are designed before any code is written. Designing is a required step: no
code is written for a task until its design exists.

## 1. Find what governs the task

The task's own records are where it starts, never all that governs it: the code it writes must also keep
every other rule that applies to it, whichever component the rule is filed under. Two sources, because
each misses what the other finds:

- **`openrecord impact --files <files>`** on the files the task is expected to touch. It lists every
  record of the components those files belong to — all of them, the same for any file of the component,
  each with its one-line description — and nothing filed under another component.
- **One `openrecord search`** over the whole store for this task. Before it, read
  `{{OPENRECORD_SHARED}}/search.md` and follow it: `--context` is the task — its title, its records'
  titles and the files it touches, in one line — and each `--question` asks what a rule about this
  change would say, one per angle of the change. It
  finds a rule filed anywhere, and ranks what is served by how much it bears on this task. Review it as
  `{{OPENRECORD_SHARED}}/review.md` says: `governs` for a record the change must keep, `unrelated`
  otherwise.

Then read, as `{{OPENRECORD_SHARED}}/reading-records.md` says:

- the task's records and their scenarios (an open run's plan is yours to read);
- every record the search marked `governs`;
- of what `impact` listed, the records whose description bears on this change. The description is
  enough to leave out a record about something else (fraud screening, for a refund); leaving out one you
  are unsure of is not.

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

## 5. The design

- **Records**: each record the design follows — the task's own and the others step 1 found — and what
  it decides here, so every choice below traces back to one.
- **Files**: each file and what changes in it.
- **Functions/interfaces**: signatures, and the existing code they reuse.
- **Libraries**: each one, with the API confirmed.
- **Tests per scenario**: for each scenario, the test that proves it, with its `@record:` annotation.
- **Local choices**: each choice taken, and why it is cheap to revert.
- **Gaps**: each significant choice no record makes, as the question a person has to answer.
