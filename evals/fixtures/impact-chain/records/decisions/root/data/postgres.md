title: Postgres is the system of record
description: Account and order data is stored in Postgres, not in a document store.
---
## Context

The service needs one durable store for account and order data, with real transactions across both.

## Decision

Postgres is the system of record for the whole service.

## Alternatives

A document store was considered and dropped: orders touch several related rows at once, and the
service would end up re-implementing transactions on top of it.

## Consequences

Every schema change goes through a migration tool, and every service that needs this data talks to
Postgres directly or through the API, never through a second copy of it.
