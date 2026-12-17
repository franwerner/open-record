title: Registry events follow the core event contract
description: Patient-registry's events follow the system-wide event contract in core; this record lists the events it publishes.
depends-on: decisions/hospital-backend/contracts/event-contract.md
---
## Context

Patient-registry publishes `patient-registered`, `demographics-updated`, `patients-merged`, `patients-unmerged`, `patient-deceased`, `patient-death-reversed`, `caregiver-linked` and `caregiver-unlinked`. The event conventions were first settled here and then promoted to core so every module uses them.

## Decision

These events follow the core event contract: event id, MRN, occurred-at and the changed fields; additive changes only; a breaking change means a new versioned event.

## Alternatives

- **Registry-specific conventions.** Rejected when the conventions were promoted to core: one contract for every module.

## Consequences

- Any change to the conventions is made in the core record, not here.
- Verification: the schema compatibility check described in the core event contract.
