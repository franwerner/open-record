---
title: The order exists before it is paid
description: Placing an order first creates it in pending payment, then charges; a failed charge leaves an unpaid order, not nothing.
status: accepted
serves: [specs/flow/review-and-place-order.md, specs/lifecycle/order-status.md]
body-hash: 7c334cba9b7108142c48fc242b9a8b66978d7b125250429c24b18aadf200c048
---

## Context

Placing an order does two things that can fail independently: writing the order and charging the card
through @actor:payment-provider. An authorisation takes 1 to 4 seconds and is answered by a system we
do not control; a timeout after 10 seconds says nothing about whether the card was charged. If the order
were written only after a successful charge, a crash between the two would leave money held on a card
with no order to explain it, and support would have to reconcile it from the provider's dashboard.

## Decision

Placing an order runs in two steps, always in this order:

1. In one database transaction, checkout creates the order in `pending-payment`, copies its lines,
   prices and addresses onto it, commits the stock reservation to it and writes `order.placed` to the
   outbox.
2. Only after that commit, payments requests the authorisation for the order's total, carrying the
   order id as reference and an idempotency key derived from it.

A successful authorisation moves the order out of `pending-payment`
(`specs/lifecycle/order-status.md`). A declined or failed one leaves the order in `pending-payment` with
its stock held: @actor:customer or @actor:guest can pay again from the order page with another card,
and the order is cancelled and its stock released when the payment window closes
(`specs/process/auto-cancel-unpaid-orders.md`). An authorisation whose outcome is unknown is resolved by
asking the provider for the payment's status with the same idempotency key, never by charging again.

## Alternatives

- **Charge first, then write the order.** Rejected: a crash or timeout after the charge leaves an
  authorisation with no order, which only manual reconciliation finds.
- **One distributed transaction across the order and the charge.** Rejected: the provider takes part in
  no transaction of ours.
- **Delete the order when the charge fails.** Rejected: the failure, the attempt and the reserved stock
  would vanish, and a retry with another card would start checkout over.

## Consequences

- Every authorisation points at an order that already exists, so nothing is ever held on a card
  without a record of why.
- `pending-payment` orders exist and must be shown, filtered out of fulfilment and reporting, and
  cleaned up by the auto-cancel job.
- Unpaid orders hold stock for the length of the payment window, not just the 15-minute reservation.
- Order numbers have gaps from cancelled unpaid orders.
