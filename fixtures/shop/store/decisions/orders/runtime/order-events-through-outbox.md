---
title: Order events go through the outbox
description: Every order status change publishes its event through the transactional outbox.
status: accepted
serves: [specs/process/send-order-confirmation.md]
depends-on: [decisions/platform/runtime/transactional-outbox.md]
body-hash: ae918eec4f909a86b3b73a68f0fce2be42b049645c2285c89b1aecc0760c1564
---

## Context

When an order changes, several components must hear about it: notifications sends the confirmation
and shipping emails, payments captures or voids, inventory releases stock, and the webhooks of @actor:merchant are
posted. Publishing to @actor:event-bus right after the database commit loses an event whenever the
process dies between the two; publishing before the commit announces changes that were rolled back.
Both happened in the prototype: some confirmations were never sent, and one cancellation email went out
for an order that was then shipped.

## Decision

Every order status change, and every change to its lines, address or shipments, writes its event to the
orders schema's own `outbox` table in the same transaction as the change
(decisions/platform/runtime/transactional-outbox.md). The relay publishes it to @actor:event-bus.

- Events: `order.placed`, `order.status_changed`, `order.confirmed`, `order.cancelled`, `order.edited`,
  `shipment.dispatched`, `order.shipment_delivered`, `order.delivered`, `order.closed`,
  `return.requested`, `return.approved`, `return.rejected`, `return.received`.
- Each event carries the order id, the order number, the order's `version` after the change, the
  previous and new status where there is one, and the time of the change. It carries no personal data;
  a consumer that needs an address reads it through the orders interface.
- Events of one order are published in `version` order. Consumers ignore an event whose version is not
  newer than the last one they applied.
- Delivery is at least once, so every consumer is idempotent on the event id.

## Alternatives

- **Publish after commit.** Rejected: an event is lost whenever the process stops between commit and
  publish.
- **Change data capture from the write-ahead log.** Rejected: it publishes table rows, not domain
  events, and ties consumers to the orders schema.

## Consequences

- An event reaches consumers after the relay's polling delay, normally under one second.
- The outbox table is written on every order change and must be pruned once events are relayed.
- Consumers must cope with duplicates and with reading the order slightly after the event.
