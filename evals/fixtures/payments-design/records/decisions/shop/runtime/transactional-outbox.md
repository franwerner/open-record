title: External calls and events go through the outbox
description: Every call to an outside provider and every event to another component is written to the outbox table in the same database transaction as the change; a worker delivers it.
---
## Context

A change that calls a provider directly can commit locally and lose the call, or make the call and roll back.

## Decision

Every call to an outside provider and every event sent to another component is written as an outbox row in the same transaction as the local change. A background worker delivers outbox rows and retries them until they succeed.

## Alternatives

Calling providers inline was dropped: a crash between the call and the commit leaves the two sides disagreeing.

## Consequences

No handler calls a provider or publishes an event directly; it writes an outbox row.
