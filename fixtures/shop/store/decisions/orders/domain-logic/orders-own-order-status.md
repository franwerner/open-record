---
title: "Only the orders component changes an order's status"
description: Other components ask for status changes through events; only orders writes the status.
status: accepted
serves: [specs/lifecycle/order-status.md]
body-hash: 9dbaa6ba441de13ec484700bd1e60eeeed41d5cea734a4e4960585d4e0e19278
---

## Context

An order's status is read by almost every component: payments captures when it ships, inventory
releases stock when it is cancelled, notifications tells @actor:customer what happened, and the back
office filters on it. In the first prototype payments, inventory and @actor:carrier integration each
updated `orders.status` directly, and two of them raced: a cancellation and a shipment event landed in
the same second and an order ended up `cancelled` with a parcel on the road. Nothing could say which
transitions were allowed, because the rules were spread over four modules.

## Decision

Only the orders module writes an order's status. The allowed transitions are the ones in
specs/lifecycle/order-status.md, enforced in one place, `Order.transition(to, reason)`, which refuses any
other move with `invalid_transition` and changes nothing.

- Other components never touch the `orders` schema. They publish a domain event
  (`payment.authorised`, `payment.authorisation_failed`, `fraud.review_required`,
  `inventory.picking_started`, `shipment.status_changed`) that @actor:event-bus delivers to orders.
- Orders handles each event in its own transaction: it loads the order, checks the transition, writes
  the new status with the order's `version` incremented, and records the change in the audit trail.
- An event whose transition is no longer allowed (a `picking_started` for a cancelled order) is
  acknowledged, logged at warning level with the order id, and has no effect.
- Every status change publishes `order.status_changed` through the outbox
  (decisions/orders/runtime/order-events-through-outbox.md), so other components learn of it the same way.
- Back-office actions by @actor:support-agent go through the same `transition` call, never a raw update.

## Alternatives

- **Let each component update the column it cares about.** Rejected: it is what produced the race, and
  the state machine would exist only as the sum of four modules.
- **A synchronous call from each component into an orders API.** Rejected: it couples the caller to
  orders being available, while an event survives an orders outage and is applied when it recovers.
- **A database trigger that rejects invalid transitions.** Rejected: it guards the column but cannot
  publish events or write the audit trail with the actor who asked.

## Consequences

- Status changes requested by other components are applied asynchronously, usually within a second;
  a screen may briefly show the previous status.
- A stale or duplicated event is harmless, because the transition check makes handling idempotent.
- Adding a state or transition is a change to one module and one lifecycle spec.
