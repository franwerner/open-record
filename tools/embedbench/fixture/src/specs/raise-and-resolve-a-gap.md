path: specs/flow/raise-and-resolve-a-gap.md
title: Raise and resolve a gap
description: When a task needs a decision nobody made, a gap is raised that blocks its tasks until a maintainer answers with an accepted record.
components: runs
initiated-by: maintainer
---
## Purpose

@actor:maintainer answers the questions a run cannot settle on its own, instead of the agent deciding.

## Main flow

1. A gap is raised with `run gap add`: a question, its kind (missing, pending or contradicts), the evidence and the tasks it blocks.
2. The blocked tasks become blocked, and their records are recorded as blocked in compliance.
3. The maintainer writes or accepts the record the question needed, in the main checkout.
4. The maintainer runs `run gap resolve` naming that accepted record.
5. Each task the gap blocked goes back to pending, unless another open gap still blocks it.

## Edge cases

- `run gaps` lists every open gap across every run.

## Scenarios

### Scenario: resolving one of two gaps keeps the task blocked

- **GIVEN** a task blocked by two open gaps
- **WHEN** the maintainer resolves one of them
- **THEN** the task stays blocked

### Scenario: resolving the last gap unblocks the task

- **GIVEN** a task blocked by one open gap
- **WHEN** the maintainer resolves it with an accepted record
- **THEN** the task goes back to pending
