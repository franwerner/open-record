title: Schema changes go through Atlas
description: Every schema change is an Atlas migration, applied in order, never a hand-run SQL script.
depends-on: decisions/api/data/pgx.md
---
## Context

Schema changes need to be ordered, reviewable, and applicable the same way in every environment.

## Decision

Every schema change is authored as an Atlas migration and applied in order; nobody runs SQL against
the database by hand.

## Alternatives

Hand-run SQL scripts were considered and dropped: nothing orders them or proves they ran everywhere in
the same sequence.

## Consequences

A schema change that is not an Atlas migration does not exist, as far as any other environment is
concerned.
