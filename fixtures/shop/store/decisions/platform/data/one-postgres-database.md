---
title: One PostgreSQL database
description: "All components share one PostgreSQL database, each in its own schema, never reading another's tables."
status: accepted
depends-on: [decisions/platform/structure/modular-monolith.md]
body-hash: d6117d21cd81d2edd11c8a924fafc716b1826c3e1e4e20d1a96fe0c13f397a41
---

## Context

Each module of the monolith (`decisions/platform/structure/modular-monolith.md`) needs durable,
transactional storage. Data volume is modest: about 2 million orders over seven years and under
200 GB in total. Placing an order must commit the order, the stock reservation's commitment and the
outbox events together. One database per module would need distributed transactions or sagas for
that, and nine databases to back up, patch and monitor.

## Decision

All components share one PostgreSQL database, each in its own schema, and none reads another's
tables.

- Every module owns one schema named after it (`catalog`, `orders`, …) and creates its tables only
  there; its migrations live in the module.
- Each module connects with its own database role, granted rights on its own schema only, so a
  query against another module's table fails with a permission error, in tests and in production.
- Cross-module data is obtained through the owner's public interface, or kept as a local copy built
  from the owner's events; foreign keys never cross schemas.
- One transaction may span several of a module's own tables and its outbox table; a request that
  changes two modules commits each module's change through that module's interface, inside one
  database transaction.
- The database runs as a primary with one synchronous standby in another availability zone, on
  PostgreSQL 16.

## Alternatives

- **One database per module.** Rejected: checkout would need a saga across four databases, and
  operations would multiply by nine.
- **One shared schema with table prefixes.** Rejected: no permission boundary, so cross-module
  joins would creep in unnoticed.
- **A document store for catalog and carts.** Rejected: a second database engine to run for data
  that fits relational tables; carts already sit in Redis.

## Consequences

- Modules cannot be scaled or tuned separately at the database level; one slow query affects
  everyone.
- Extracting a module later means moving one schema, which is possible because nothing joins
  across schemas.
- Backups, migrations and failover are done once (`decisions/platform/data-lifecycle/nightly-backups.md`).
