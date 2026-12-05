---
title: Order lines copy their prices
description: An order line keeps the price, discounts and tax it was sold at, independent of later catalog changes.
status: accepted
body-hash: 533e6a3e417fb37258d48f6fef1a4df4120c4e22d2991f1d978cc32e71cd4ac4
---

## Context

An order is an accounting document and the basis for refunds. The catalog's prices change often:
scheduled price changes, sales, currency updates. Coupons expire and tax rates are revised. If an
order line only pointed at its variant, a refund issued after a price change would be computed against
the wrong amount, and an invoice reprinted a year later would not match what @actor:customer paid.
Carts recompute prices on every read (decisions/cart/domain-logic/prices-recomputed-on-read.md), so
the moment of placing the order is the last time a price can be fixed.

## Decision

When an order is placed, each order line copies everything needed to reproduce its amount, and never
reads the catalog for it again:

- `variant_id`, plus `sku`, product title and variant options as they were, for display;
- `unit_price` in integer minor units and the order's ISO 4217 `currency`;
- `quantity`;
- each discount applied to the line, with the coupon code and amount, and the line's share of any
  order-level discount;
- `tax_rate` in basis points, `tax_amount` and the tax class used;
- `line_total` = unit price × quantity − discounts + tax.

Shipping is copied onto the order the same way, with the option name and price quoted. The order's
totals are the sum of its lines plus shipping, stored and never recomputed from the catalog. Only an
explicit edit (decisions/orders/domain-logic/edits-recalculate-totals.md) rewrites a line, and it
prices the new line at the catalog price of the moment of the edit.

## Alternatives

- **Reference the variant and price history.** Rejected: rebuilding an amount from a history table and
  the coupon and tax tables of the time is fragile, and a single missing row breaks a refund.
- **Store only the order total.** Rejected: partial refunds and returns need the amount of each line.

## Consequences

- Order lines are wider and duplicate catalog data; at about 4 lines per order this is a few hundred
  bytes per order.
- A product renamed or archived still shows correctly on past orders.
- Refunds and returns are computed from the line alone, without the catalog.
