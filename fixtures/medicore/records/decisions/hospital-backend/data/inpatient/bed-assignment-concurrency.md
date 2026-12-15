title: Bed assignment protected by optimistic locking
description: Bed rows carry a version; two concurrent assignments of the same bed cannot both succeed.
serves: specs/flow/inpatient/assign-bed.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Several bed managers, and reassignments, can target the same bed at once.

## Decision

Each bed row carries a version for optimistic locking; an assignment with a stale version fails and the user sees the bed's current state.

## Alternatives

None recorded beyond following the same choice as for scheduling slots.

## Consequences

- Verification: a test with concurrent assignments of one bed.
