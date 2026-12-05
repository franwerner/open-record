---
title: Events leave through a transactional outbox
description: Domain events are written to an outbox table in the same transaction as the change, and relayed to the event bus.
status: accepted
depends-on: [decisions/platform/data/one-postgres-database.md]
body-hash: cb6fb8b6fa5b2b979aadb02606aebd58f7226e9dbe4c15cb766b7534b045ed4e
---

## Context

Modules react to each other's changes through domain events: an order placed triggers its
confirmation email, a shipment triggers the capture of the payment. If a module commits its change
and then publishes the event, a crash in between loses the event; if it publishes first and the
commit fails, consumers act on something that never happened. Both have happened in comparable
systems: a captured payment with no shipped order is a refund and an apology.

## Decision

Domain events are written to an outbox table in the same transaction as the change, and relayed to
@actor:event-bus.

- Each module has an `outbox` table in its own schema
  (`decisions/platform/data/one-postgres-database.md`). A row holds the event id (UUID), type such
  as `order.placed`, aggregate id, payload as JSON, `occurred_at` and the trace id of the request.
- The relay process reads unsent rows in order of insertion, publishes them to @actor:event-bus,
  and marks them sent. It polls every 200 ms and claims rows with `SKIP LOCKED`, so two relay
  instances never publish the same row at once.
- Delivery is at least once: a relay crash after publishing and before marking can publish a row
  twice. Every consumer deduplicates on the event id and keeps the ids it processed for 7 days.
- Events of one aggregate are published in the order they were written; there is no ordering
  across aggregates.
- Sent rows are deleted after 3 days; a row unsent for over 1 minute raises an alert.
- An event's payload is versioned by a `schema_version` field; consumers accept the current and
  the previous version.

## Alternatives

- **Publish after commit.** Rejected: a crash between the two loses events silently.
- **Change data capture from the write-ahead log.** Rejected: an extra component to run, and it
  publishes table changes rather than domain events.
- **Distributed transaction across the database and the bus.** Rejected: not supported by the bus,
  and slow where it is supported.

## Consequences

- Events arrive 200 ms to a few seconds after the change, never at the same moment.
- Every consumer must be idempotent and tolerate duplicates.
- Event payloads are a contract between modules and are changed like an API.
