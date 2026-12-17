title: Reference ranges are versioned lab data, not code
description: Reference ranges and critical limits by age and sex are lab-maintained data, versioned and audited, approved by a lab supervisor; each result stores the range version used.
serves: specs/rule/orders/result-coding-and-ranges.md specs/flow/orders/maintain-reference-ranges.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Labs change ranges when reagents or methods change. Clinical scales, by contrast, are fixed in code (see the core clinical scales decision).

## Decision

- Reference ranges and critical limits are data in the orders schema, maintained by the lab: a @actor:lab-technician proposes, a lab supervisor approves.
- Every change creates a new audited version; each result stores the version it was judged against.

## Alternatives

- **Ranges fixed in code, like clinical scales.** Not chosen: range changes follow the lab's reagent lots, not MediCore releases.

## Consequences

- An old result always shows the range it was flagged with.
- Verification: a test that a result keeps its range version after a change.
