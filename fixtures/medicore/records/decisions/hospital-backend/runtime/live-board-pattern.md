title: Live boards: denormalised board table plus Server-Sent Events
description: Every live board (ED tracking board, bed board) reads a denormalised table updated in the same transaction as each change, and is pushed to clients with Server-Sent Events.
serves: specs/flow/emergency/view-ed-tracking-board.md specs/flow/inpatient/view-bed-board.md specs/quality/emergency/board-performance.md specs/quality/inpatient/bed-board-performance.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The ED tracking board and the bed board are read constantly by many screens and must update by themselves within seconds. First settled for the ED, then promoted so every live board follows it.

## Decision

- Each live board has a denormalised table in its module's schema, one row per item shown, updated in the same transaction as every change that affects it.
- Board changes are pushed from the backend to clients over Server-Sent Events.

## Alternatives

- **WebSockets.** Rejected: boards only need server-to-client pushes, and SSE passes through the hospital proxies without extra configuration.
- **Polling.** Rejected: the load of every board polling every few seconds.

## Consequences

- Every write path that affects a board must update its row.
- Clients must reconnect and re-read after a dropped connection.
- Verification: a test per write path that the board row matches the source, and the board freshness targets.
