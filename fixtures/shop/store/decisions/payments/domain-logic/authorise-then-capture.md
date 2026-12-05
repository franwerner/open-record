---
title: Authorise at checkout, capture at shipment
description: A card is authorised when the order is placed and captured only when it ships.
status: accepted
serves: [specs/process/capture-authorized-payments.md, specs/lifecycle/payment-status.md]
body-hash: 8c8f0c2492ce1000ea1e8cf15ad1470dbc8914c18d12a4c40b294dfcb0438726
---

## Context

Orders are paid when placed but can be cancelled until picking starts, and some lines turn out to be
unavailable at the warehouse. Charging the full amount at checkout meant refunding every cancellation,
paying the provider's fee twice, and leaving @actor:customer without the money for 5 to 10 days while the
refund travelled back. Card schemes also expect goods to be charged when they ship.

## Decision

A card is authorised when the order is placed and captured only when it ships.

- Placing the order authorises the order's total in its currency. The authorisation holds the funds
  on the card without moving them.
- When a shipment is handed to @actor:carrier, payments captures the amount of that shipment's lines,
  plus shipping and tax on the first shipment (`specs/process/capture-authorized-payments.md`). An order
  shipped in several parcels is captured in several partial captures; the last one captures the rest.
- Cancelling an order before it ships voids the authorisation. Removing lines before shipping lowers
  what will be captured; the unused part is released when the last capture is made.
- An authorisation is valid for 7 days. An order not shipped by day 6 is re-authorised for the
  uncaptured amount; a failed re-authorisation holds the order and tells @actor:support-agent.
- Store credit used on an order is spent at placement, not captured; only the card part follows this rule.

## Alternatives

- **Charge in full at checkout.** Rejected: every cancellation becomes a refund with a fee and a delay.
- **Capture at delivery.** Rejected: delivery can come after the 7-day authorisation expires, and
  goods would have left unpaid.
- **Capture one day after placing.** Rejected: cancellations after that day would still need refunds.

## Consequences

- Cancelling before shipment costs nothing and returns nothing, because nothing was taken.
- Capture can fail days after placing, with the goods already packed; failed captures need a retry
  policy (`decisions/payments/runtime/capture-retry-policy.md`).
- Payment status has partially captured states, and refunds point at captures, not at the order.
