---
title: Guard the end of a turn
description: When the agent ends a turn with a task still in progress or code changed outside any task, the guard blocks it once and then lets it go.
status: accepted
components: [guard, runs]
initiated-by: [agent-harness]
body-hash: c96ad061d29a1d4a47d62d84b89fc28b98cc52540a47b63c9b770c314bbbe64e
---

## Purpose

Make sure an agent never leaves a task open or code changed without a task by accident, without trapping
an agent that only wants to ask a question.

## Trigger

@actor:agent-harness reports that the agent is ending its turn.

## Main flow

1. The guard checks whether a run task is still in progress.
2. The guard checks whether the session changed code that no task covers, against the session's photo.
3. Either one blocks the agent once, telling it to close the task, raise a gap, or say it is waiting on the person.
4. If the agent ends its turn again, it is let go and the person is told what was left open.

## Edge cases

- It never runs a check; finishing a task is the only place checks run.
- The session's photo, taken at session start, tells changed during this session apart from already like that.

## Scenarios

### Scenario: blocked once then released

- **GIVEN** a task still in progress
- **WHEN** the agent ends its turn twice
- **THEN** the first end is blocked and the second is let go

### Scenario: untracked code change caught

- **GIVEN** a shell command that changed a code file with no task in progress
- **WHEN** the agent ends its turn
- **THEN** the turn is blocked once, naming the changed file
