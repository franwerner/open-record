---
title: Guard a tool call
description: Before every tool call of a protected session, the guard allows reads, denies store and configuration edits, and allows code edits only during a run task.
status: accepted
components: [guard]
initiated-by: [agent-harness]
body-hash: b586de6f29926220cb59aea5af468d9a71e52df5d38219941fbc0608fc060e2c
---

## Purpose

Keep a coding agent inside openrecord's rules with a real block, enforced before the write happens.

## Trigger

@actor:agent-harness is about to run a tool call in a protected session.

## Main flow

1. A read, or a tool the guard does not recognise, is allowed.
2. An edit of the store is denied, and the reason names the command that writes that file.
3. An edit of the agent's own configuration is denied.
4. An edit of code is allowed only while a task of that file's repository's run is in progress.
5. A shell command is scanned for anything that looks like a direct write into the store or the configuration, and denied with an explanation if so.

## Edge cases

- The main checkout, where no run works, is always denied for code edits.
- A file a check names as its configuration is denied even during a task.
- Files outside the repository, and repositories with no store, are never gated.
- Run state that cannot be read denies, naming the file.

## Scenarios

### Scenario: store edit denied with the right command

- **GIVEN** a protected project
- **WHEN** the agent edits a record file directly
- **THEN** the edit is denied and the reason names `record write`

### Scenario: code edit allowed during a task

- **GIVEN** a run with a task in progress
- **WHEN** the agent edits a code file in that run's worktree
- **THEN** the edit is allowed
