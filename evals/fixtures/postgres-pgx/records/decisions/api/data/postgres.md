title: Persistence uses Postgres
description: The service stores its data in Postgres, chosen over MySQL and SQLite.
---
## Context

The service needs a primary store for everything that outlives a request: accounts, orders, and the
records this project itself keeps. The choice has to hold for years, so it needs to be boring,
well-understood, and able to grow with the schema rather than against it.

## Decision

The service stores its data in Postgres.

## Alternatives

- **MySQL.** Rejected: weaker support for the JSON and array columns several features already lean on,
  and the team has less operational experience with it.
- **SQLite.** Rejected: fine for a single process, but this service runs as several replicas against
  one shared database, which a file-based engine does not support.

## Consequences

Running Postgres means operating a separate stateful service rather than a file next to the
application, which costs an on-call rotation that knows how to manage it. In exchange, the service gets
transactions, constraints, and a query planner mature enough to trust with ad hoc reporting later.
