title: Tracking board updates pushed with Server-Sent Events
description: The backend pushes ED board changes to staff-web with Server-Sent Events.
serves: specs/flow/emergency/view-ed-tracking-board.md specs/quality/emergency/board-performance.md
depends-on: decisions/hospital-backend/runtime/live-board-pattern.md
---
## Context

The ED board must update by itself on every open screen within seconds, without anybody reloading it.

## Decision

The ED tracking board follows the core live-board pattern: the backend pushes board changes to staff-web over Server-Sent Events.

## Alternatives

- **WebSockets.** Rejected: the board only needs server-to-client pushes, and SSE passes through the hospital proxies without extra configuration.
- **Polling.** Rejected: the load of every board polling every few seconds.

## Consequences

- Clients must reconnect and re-read the board after a dropped connection.
- Verification: a test that a change reaches a connected client, and the board freshness target.
