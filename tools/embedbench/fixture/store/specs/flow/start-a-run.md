---
title: Start a run
description: A maintainer starts a unit of work over the next roadmap wave, a named scope or a reason, in a git worktree of its own.
status: accepted
components: [runs]
initiated-by: [maintainer]
body-hash: d4d1b562ec71fd684a8e90c93c7740b0eb682c0055356a4f502e3411401b18a2
---

## Purpose

@actor:maintainer opens a run so code can change, isolated from other runs and from the person's own work.

## Main flow

1. The maintainer runs `run start` bare, over a scope, or for a reason no record stands behind.
2. The binary checks the whole store is valid.
3. The binary creates a git worktree next to the repository on a branch of its own.
4. The binary copies the store in as it stands, uncommitted records included, but not uncommitted code.
5. The binary runs the project's preparation commands in the new worktree.
6. The binary answers with the plan: every record in scope, its compliance state, its checks and its scenarios.

## Edge cases

- A bare start takes records from wave 0 only and leaves out records another open run holds.
- A run for a reason has an empty plan.
- If any step fails, the worktree, branch and run are removed again.

## Scenarios

### Scenario: failed start leaves nothing behind

- **GIVEN** a preparation command that fails
- **WHEN** the maintainer starts a run
- **THEN** no worktree, branch or run remains

### Scenario: start refused over an invalid store

- **GIVEN** a store with a validation error
- **WHEN** the maintainer starts a run
- **THEN** the run is refused
