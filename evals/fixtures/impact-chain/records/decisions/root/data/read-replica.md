title: A read replica might help reporting
description: Not decided: whether reporting queries need their own replica, separate from Postgres.
status: pending
depends-on: decisions/root/data/postgres.md
---
## Context

Reporting queries are getting heavier, and it is not yet clear whether they need to run against a
replica instead of the primary.

## Decision

Undecided. Whoever picks this up next needs real numbers on reporting's actual load before choosing.

## Alternatives

Running reporting against the primary, unchanged, is the default until this is decided.

## Consequences

None yet — nothing has been chosen.
