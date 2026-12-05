---
title: Close or abandon a run
description: A maintainer ends a run by closing it, keeping its branch for the pull request, or by abandoning it with everything it holds.
status: accepted
components: [runs]
initiated-by: [maintainer]
body-hash: fe345aed66e5931b2aec66a35a52e31c0139d2682b00e6fbd65781139db59a5c
---

## Purpose

@actor:maintainer ends a run without removing its worktree by hand.

## Main flow

1. The maintainer follows the run with `run status`, which shows tasks, what blocks them, and drift since the plan.
2. The maintainer closes a finished run with `run close`, which removes the worktree and keeps the branch.
3. Or the maintainer abandons a run in any state with `run abandon`, which removes worktree, branch and uncommitted work.

## Edge cases

- `run close` refuses while a task is in progress or the worktree has uncommitted changes.
- A closed run is awaiting merge and still holds its records until its branch is merged.
- `run status` never updates the plan.

## Scenarios

### Scenario: close refused with uncommitted changes

- **GIVEN** a run whose worktree has uncommitted changes
- **WHEN** the maintainer closes it
- **THEN** the close is refused

### Scenario: abandon removes everything

- **GIVEN** a run with a task in progress
- **WHEN** the maintainer abandons it
- **THEN** its worktree and branch are removed
