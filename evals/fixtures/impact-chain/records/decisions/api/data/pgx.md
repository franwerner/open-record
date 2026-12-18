title: pgx is the Postgres driver
description: Database access from the API goes through pgx, never database/sql.
depends-on: decisions/root/data/postgres.md
serves: specs/flow/sign-up.md
---
## Context

The API needs a Postgres driver with native support for the types and the connection pooling the
service relies on.

## Decision

The API talks to Postgres through pgx, not database/sql with a generic driver underneath.

## Alternatives

database/sql plus lib/pq was considered and dropped: it is in maintenance mode, and pgx's native
protocol support is measurably faster for the service's query shapes.

## Consequences

Every query in the API goes through pgx's own API, not database/sql's generic one.
