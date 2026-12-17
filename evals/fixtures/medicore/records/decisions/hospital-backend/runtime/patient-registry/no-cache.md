title: No cache in patient-registry
description: Patient-registry reads always go to PostgreSQL; there is no cache.
---
## Context

Patient identity changes through merges, deaths and registry pushes, and a stale identity is a patient-safety risk.

## Decision

Patient-registry has no cache. Every read goes to PostgreSQL.

## Alternatives

- **Caching patient lookups.** Not adopted now; to be revisited only if measured load requires it, with a recorded invalidation strategy.

## Consequences

- No invalidation to get wrong after a merge or a death.
- Verification: the dependency diff shows no cache in patient-registry.
