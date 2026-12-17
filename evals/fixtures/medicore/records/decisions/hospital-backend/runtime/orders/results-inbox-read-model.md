title: Results inbox as a read model per responsible physician
description: Each responsible physician's results inbox is a read model updated by result events, following the core live-board pattern.
serves: specs/flow/orders/review-and-acknowledge-results.md specs/quality/orders/result-delivery.md
depends-on: decisions/hospital-backend/runtime/live-board-pattern.md
---
## Context

Clinicians open their inbox constantly; it must be current within seconds of a release.

## Decision

The results inbox is a read model with one row per result per responsible physician, updated on result events, and pushed to open inboxes like a live board.

## Alternatives

None recorded beyond following the board pattern.

## Consequences

- Verification: a test that a released, corrected or acknowledged result updates the inbox.
