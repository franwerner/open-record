title: Event contract: identifiers plus changed fields, additive changes only
description: Every module's events carry event id, the subject's identifier, occurred-at and the changed fields; changes are additive only and a breaking change means a new versioned event.
depends-on: decisions/hospital-backend/structure/modulith-events-and-kafka.md
---
## Context

Every module publishes domain events, and some leave the monolith through Kafka, where MediCore cannot see every consumer. First settled for patient-registry, then promoted to apply to all modules.

## Decision

- Every event carries an event id, the identifier of what it is about (for patients, the MRN), the time it occurred and the changed fields.
- Changes to an event are additive only. A breaking change means a new, versioned event, published alongside the old one until its consumers have moved.

## Alternatives

- **Thin events carrying only identifiers.** Rejected: consumers such as the integration engine would have to call back into the monolith for the data.

## Consequences

- Consumers can deduplicate by event id.
- Verification: a schema compatibility check on every change to an event.
