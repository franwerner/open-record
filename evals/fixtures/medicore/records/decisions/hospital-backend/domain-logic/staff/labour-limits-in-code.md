title: Labour limits fixed in code
description: Rota labour limits are implemented in code and versioned with releases, because they are legal limits.
serves: specs/rule/staff/rota-labour-limits.md
---
## Context

The limits on continuous hours and rest come from labour law and hospital policy.

## Decision

The limits are implemented in code and change only through a reviewed release, as clinical scales do.

## Alternatives

- **Configuration the hr-scheduler can change with approval.** Rejected: they are legal limits.

## Consequences

- A change in the law needs a release.
- Verification: property-based tests of each limit.
