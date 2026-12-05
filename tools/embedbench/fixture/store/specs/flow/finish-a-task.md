---
title: Finish a task
description: "A maintainer finishes a run task; the binary works out the changed files, runs the checks that apply and records compliance when a record's last task is done."
status: accepted
components: [runs, verify]
initiated-by: [maintainer]
body-hash: 12401174f4031941f5015f97a5fbe4c79547ac338fe3a78f0271809690f89d27
---

## Purpose

@actor:maintainer closes a task only when the checks the records name pass, without saying which files
changed.

## Main flow

1. The maintainer runs `run task done` for the task in progress.
2. The binary compares the worktree against the snapshot taken at task start: created, modified and deleted files.
3. The binary runs every check that works on changed files, over the created and modified files, and every check enforcing one of the task's records.
4. When every check passes, the task is done.
5. When the last task covering a record is done, the binary writes that record's compliance event: implemented, adopted or verified.

## Errors facing the actor

- A check fails: nothing is written and the task stays in progress against the same snapshot.
- A scenario lost its last annotated test: refused.

## Edge cases

- A task that changed nothing is a verification: the checks run over the files its records govern.
- Files outside what the task said it would touch are a warning, never a refusal.

## Scenarios

### Scenario: failing check keeps the task open

- **GIVEN** a task in progress and a check that fails on a modified file
- **WHEN** the maintainer finishes the task
- **THEN** the task stays in progress and no compliance is written

### Scenario: deleting the last test refused

- **GIVEN** a scenario whose only annotated test was deleted during the task
- **WHEN** the maintainer finishes the task
- **THEN** the command is refused
