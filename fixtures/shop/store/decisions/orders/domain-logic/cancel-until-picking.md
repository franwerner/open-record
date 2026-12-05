---
title: Orders can be cancelled until picking starts
description: A customer can cancel an order until the warehouse starts picking it; after that it is a return.
status: accepted
serves: [specs/flow/cancel-an-order.md]
body-hash: a72cc034424a0ea76e167fc6f3b4e77d606d80a0ae762a5ea65e2fa5ef65aecc
---

## Context

@actor:customer often changes their mind within the first hours: about 3% of orders get a cancellation
request, most within two hours of placing. Cancelling is cheap until the warehouse touches the order;
once @actor:warehouse-staff have picked items, stopping means putting them back on the shelf, and once
the parcel is with @actor:carrier it cannot be stopped at all. The card was only authorised at placing
(decisions/payments/domain-logic/authorise-then-capture.md), so cancelling before shipment costs no
refund.

## Decision

An order can be cancelled while its status is `pending-payment`, `on-hold` or `confirmed`. The moment
picking starts the order moves to `picking` and cancellation is refused; from then on the way out is a
return after delivery (decisions/orders/domain-logic/returns-within-30-days.md).

- @actor:customer cancels from the order page; @actor:support-agent can cancel any order in the same
  states from the back office, with a reason.
- Picking is the boundary because it is the first step that consumes warehouse work. The inventory
  module emits `inventory.picking_started` when the first item of the order is scanned.
- Cancelling and picking race on the order's `version`: whichever commits first wins. A cancellation
  that loses is answered with `order_already_in_fulfilment`.
- On cancellation the authorisation is voided, the committed stock reservation is released and
  `order.cancelled` is published. The order keeps all its lines for the record.
- Partial cancellation of single lines is not offered; @actor:support-agent can remove lines through
  an edit instead.

## Alternatives

- **Cancellable until shipped.** Rejected: picking and packing would be wasted on about one order in
  thirty, and items would need restocking under time pressure.
- **Cancellable only within a fixed time, such as one hour.** Rejected: orders placed at night wait
  hours before picking, and refusing a free cancellation then only creates a return.

## Consequences

- The cancel button disappears as soon as picking starts, which can be minutes after placing at busy
  times; the order page says why.
- Cancellation never involves a refund, only a void, so it is immediate for @actor:customer.
- Inventory and orders must agree on one event marking the start of picking.
