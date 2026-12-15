title: Timeline read from a projection table
description: The patient timeline reads a projection table in the ehr schema: ehr's own entries are written to it in the same transaction, other modules' entries arrive through their events.
serves: specs/flow/ehr/view-patient-timeline.md specs/quality/ehr/timeline-performance.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md decisions/hospital-backend/structure/modulith-events-and-kafka.md
---
## Context

The timeline shows entries owned by several modules (encounters and notes in ehr, results in orders, documents, and more), and must load fast for long histories. No module may read another module's schema.

## Decision

- The ehr schema holds a timeline projection table, one row per entry, ordered by clinical time.
- ehr's own entries are written to it in the same transaction as the entry.
- Entries owned by other modules are added from their published events, so they can appear a moment after they are committed.

## Alternatives

- **A union query across modules at read time.** Not chosen: it would read other modules' schemas.

## Consequences

- The timeline can lag slightly for entries from other modules.
- Verification: a test per entry type that it appears on the timeline.
