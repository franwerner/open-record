---
title: Payment events are append-only
description: Every payment state change is a new event row; rows are never updated.
status: accepted
serves: [specs/lifecycle/payment-status.md]
body-hash: 838095e08be0387d93cb824184344cabb55037facbab985e8562de7863d95933
---

## Context

A payment changes state many times: authorised, challenged, partially captured, captured, refunded,
disputed. With one row updated in place, a late webhook overwrote `refunded` with `captured`, and the
history needed to answer a dispute or an accountant had to be rebuilt from provider exports. Payment
records are financial records and must be kept seven years with the orders.

## Decision

Every payment state change is a new row in `payment_events`; rows are never updated or deleted.

- A row holds the payment id, a per-payment sequence number, the event type, the amount and currency it
  concerns, the provider reference and idempotency key, who or what caused it (a job, a webhook event
  id, a staff member) and two times: when it happened at the provider and when we recorded it.
- The current state of a payment is its last event by sequence. A `payments` summary row (status,
  authorised, captured and refunded totals) is updated in the same transaction as each insert, for
  reads; it can be rebuilt from the events.
- The application's database role has `INSERT` and `SELECT` on `payment_events`, and no `UPDATE` or
  `DELETE`.
- An event that arrives late or out of order is still appended, but changes the summary only if its
  transition is allowed from the current state (`specs/lifecycle/payment-status.md`); otherwise it is
  flagged for review.
- Events are kept seven years, like the orders they belong to.

## Alternatives

- **One payments row updated in place.** Rejected: history is lost and late writes overwrite newer state.
- **An audit table written by triggers.** Rejected: the audit then depends on every write path firing
  the trigger, and the main table can still be wrong.
- **Full event sourcing with no summary row.** Rejected: every read would replay events.

## Consequences

- Any past state of a payment can be shown, with who caused it and when.
- The summary row is derived data and needs a rebuild command and a periodic consistency check.
- The table only grows; at today's volume it is about 4 million rows a year.
