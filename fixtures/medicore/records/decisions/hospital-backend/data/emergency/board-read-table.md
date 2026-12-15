title: Denormalised board table updated in the same transaction
description: The tracking board reads a denormalised board table in the emergency schema, updated in the same transaction as every ED change.
serves: specs/flow/emergency/view-ed-tracking-board.md specs/quality/emergency/board-performance.md
depends-on: decisions/hospital-backend/runtime/live-board-pattern.md decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The board shows, for up to 150 active visits, data spread over visits, triage, boxes, assignments and flags, and is read constantly by every screen.

## Decision

Following the core live-board pattern, the emergency schema holds a denormalised board table with one row per active visit. Every ED change updates it in the same transaction. The board, its SSE pushes and the downtime snapshot read only this table.

## Alternatives

- **Joining the source tables on every read.** Not chosen; the reasons beyond the proposal itself were not recorded.

## Consequences

- The board can never show a state that was not committed, and never lags behind a commit.
- Every ED write path must update the board row; a missed path leaves the board stale.
- Verification: a migration linter, and a test per ED flow that the board row matches the source after it.
