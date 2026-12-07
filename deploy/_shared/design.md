# Designing a solution and a task

How a solution and a task are designed before any code is written. Designing is a required step: no
code is written for a task until its design exists.

## 1. Read what governs the task

- Read the task's records and scenarios (an open run's plan is yours to read; what else you may read is
  in `{{OPENRECORD_SHARED}}/reading-records.md`).
- Run `openrecord impact --files <files>` on the files the task is expected to touch, and read the
  records it names: they govern the change too.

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

- **Files**: each file and what changes in it.
- **Functions/interfaces**: signatures, and the existing code they reuse.
- **Libraries**: each one, with the API confirmed.
- **Tests per scenario**: for each scenario, the test that proves it, with its `@record:` annotation.
- **Local choices**: each choice taken, and why it is cheap to revert.
- **Gaps**: each significant choice no record makes, as the question a person has to answer.
