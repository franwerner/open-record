title: Only orders changes an order's status
description: An order's status is changed only by the orders component; other components publish an event and orders reacts.
---
## Context

Two components writing the same status field disagree about what happened last.

## Decision

Only the orders component writes an order's status. Another component that needs it changed publishes an event; orders applies it.

## Alternatives

Letting payments set the status directly was dropped: it bypasses the order's own rules.

## Consequences

A refund that should mark an order as refunded publishes an event for orders.
