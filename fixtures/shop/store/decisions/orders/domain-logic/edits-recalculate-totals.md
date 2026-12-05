---
title: Editing an order recalculates everything
description: "Changing an order's items or address recalculates taxes, shipping and the authorised amount."
status: accepted
serves: [specs/flow/edit-an-order-before-shipping.md]
body-hash: 24563c64ae1ede1877950118ed2daa435b47e77493e9ff7e8e20dbe27962e235
---

## Context

About 2% of orders need a change after placing: a wrong size, a missing item, a typo in the address.
@actor:support-agent used to cancel and recreate the order, which voided the authorisation, lost the
original coupon, and confused @actor:customer with two order numbers. Any change to items or address
changes the tax (rates depend on the destination and the product's tax class), the shipping price
(weight and destination) and so the amount the card must cover. A total that is not recomputed would
capture the wrong amount at shipment.

## Decision

Editing an order recomputes its lines, discounts, taxes, shipping and total exactly as checkout would,
and adjusts the authorised amount to match.

- Items can be added, removed or changed in quantity while the order is `confirmed` or `on-hold`, before
  picking. The shipping address can change until the first label is created.
- New lines are priced at the current catalog price; existing lines keep their snapshot price
  (decisions/orders/data/order-lines-snapshot-prices.md). Coupons on the order are re-evaluated against
  the new lines and dropped if they no longer apply.
- Taxes are recomputed through the tax service and shipping is requoted for the new weight and
  address. Stock for added units is committed at once; if it is not available the edit is refused.
- If the new total is lower, the authorisation is kept and the capture at shipment takes the lower
  amount; the rest is released.
- If it is higher, payments requests an incremental authorisation for the difference. If the provider
  refuses, @actor:customer gets a payment link valid for 24 hours; the edit stays pending and the order
  keeps its previous content until the link is paid, or the edit is discarded.
- @actor:customer is emailed the new totals after every applied edit.

## Alternatives

- **Cancel and re-place the order.** Rejected: two order numbers, a lost coupon, and a void plus a new
  authorisation for one change.
- **Change items without recomputing tax and shipping.** Rejected: invoices would be wrong.

## Consequences

- Edits depend on the tax service and @actor:carrier rates being available, like checkout.
- An order can sit with a pending edit for up to 24 hours, which delays its picking.
- Every edit is in the audit trail with the totals before and after.
