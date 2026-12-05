---
title: Edit an order before shipping
description: A support agent changes items or the address of an order not yet shipped, and totals are recalculated.
status: accepted
components: [orders, payments]
initiated-by: [support-agent]
body-hash: aacdfc287652a8b74dd9aea1b5eb3b995c1359309ae70f0369d1a7b14fb14662
---

## Purpose

@actor:support-agent changes the items or the shipping address of an order that has not shipped, and
the order's totals and authorised amount follow
(decisions/orders/domain-logic/edits-recalculate-totals.md).

## Main flow

1. @actor:support-agent opens the order in the back office and chooses "Edit order".
2. @actor:support-agent adds, removes or changes the quantity of lines, or changes the shipping address.
3. The back office shows a preview: new lines, discounts, tax, shipping and total, next to the old ones.
4. @actor:support-agent confirms the edit with a reason.
5. The inventory module commits stock for added units and releases stock for removed ones.
6. The payments module adjusts the authorisation to the new total with @actor:payment-provider.
7. The orders module applies the new lines and totals, increments the order's version, records the edit
   in the audit trail and publishes `order.edited`.
8. @actor:customer receives an email with the updated order and totals.

## Branches

- **[2] The order is in `picking` or later** → item changes are not offered; the address can still be
  changed until the first label is created.
- **[5] An added unit is not available** → the edit is refused with `out_of_stock` and nothing changes.
- **[6] The new total is higher and the incremental authorisation is refused** → the edit is kept as
  pending, @actor:customer is emailed a payment link valid for 24 hours, and the order keeps its
  previous content until it is paid; an unpaid link discards the edit.

## Scenarios

### Scenario: Size change at the same price

- **GIVEN** a `confirmed` order with 1 shirt in size M, and size L available
- **WHEN** @actor:support-agent replaces it with size L
- **THEN** the total is unchanged, the M unit is released, the L unit is committed and the edit is in
  the audit trail

### Scenario: Higher total refused by the provider

- **GIVEN** a `confirmed` order authorised for 5,000 minor units
- **WHEN** an edit raises the total to 6,200 and @actor:payment-provider refuses the extra 1,200
- **THEN** the edit is pending, @actor:customer receives a payment link, and the order still has its
  original lines

### Scenario: Item change refused after picking started

- **GIVEN** an order in `picking`
- **WHEN** @actor:support-agent opens "Edit order"
- **THEN** only the shipping address can be changed
