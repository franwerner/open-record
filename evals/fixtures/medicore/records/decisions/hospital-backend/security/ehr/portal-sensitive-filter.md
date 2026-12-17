title: One portal visibility filter in the ehr query layer
description: Every portal read goes through a single filter in the ehr query layer that applies portal-record-visibility; no portal path reads the record any other way.
serves: specs/rule/ehr/portal-record-visibility.md
---
## Context

The portal must never show hidden categories, notes before 72 hours, or results before their release conditions, whatever screen asks.

## Decision

All portal reads of the clinical record go through one filter in the ehr query layer that applies portal-record-visibility. Portal endpoints cannot read the record any other way.

## Alternatives

- **Filtering in each portal endpoint.** Not chosen: one missed endpoint would leak.

## Consequences

- Verification: import rules so portal endpoints only use the filtered query layer, and tests of each visibility rule through it.
