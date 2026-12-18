title: pgx as the database driver
description: Database access uses pgx directly, without an ORM.
depends-on: decisions/api/data/postgres.md
---
## Context

Postgres has a mature set of Go drivers, and some of them come as an ORM layered on top. Whatever is
chosen here, every query in the codebase goes through it.

## Decision

Database access uses pgx directly, without an ORM.

## Alternatives

- **database/sql with lib/pq.** Rejected: pgx exposes Postgres-specific features (COPY, native array and
  JSONB types) that database/sql's generic interface does not, and this project uses several of them.
- **An ORM on top of a driver.** Rejected: most queries here are already simple, and an ORM would hide
  exactly the SQL the team wants to be able to read and tune directly.

## Consequences

Every query is hand-written SQL against pgx's API, so a schema change means updating queries by hand
rather than regenerating a model. This decision only makes sense while the service still uses Postgres:
if that changed, pgx would have no role to play.
