title: Nurse worklist as a pushed read model
description: Each nurse's administration worklist is a read model following the live-board pattern, pushed to nurse-mobile.
serves: specs/flow/medication-administration/view-administration-worklist.md specs/quality/medication-administration/mar-timeliness.md
depends-on: decisions/hospital-backend/runtime/live-board-pattern.md
---
## Context

The worklist must reflect order changes within seconds on every device.

## Decision

The worklist is a read model per nurse, updated with every order and dose change, and pushed to nurse-mobile following the live-board pattern.

## Alternatives

None recorded beyond the core pattern.

## Consequences

- Verification: a test that a discontinued order disappears from the worklist.
