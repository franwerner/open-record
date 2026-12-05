---
title: Stock is counted per warehouse
description: On-hand stock is kept per variant and warehouse, and the storefront shows their sum.
status: accepted
serves: [specs/flow/view-a-product.md]
body-hash: 6e98e07851ea3e6f3e3744278b8230bbe1ac17c793fcb72f700d781c51f11b7b
---

## Context

Shopfront ships from three warehouses: Rotterdam (`NL-RTM`), Leipzig (`DE-LEJ`) and Manchester
(`GB-MAN`). The same variant is stocked in several of them in different quantities. Picking needs to know
what is on the shelf in one building; allocation needs to choose a building
(decisions/inventory/domain-logic/nearest-warehouse-first.md); the storefront only needs to know whether
a variant can be bought. A single stock number per variant cannot answer the first two.

## Decision

On-hand stock is kept per variant and warehouse, and everything else is derived from it.

- `stock_levels` has one row per variant and warehouse: `on_hand` (units physically there and sellable)
  and `committed` (units allocated to placed orders not yet shipped from there), with a `version`.
- `stock_summary` has one row per variant with the sums of `on_hand` and `committed` across warehouses,
  plus `held`, the units in active checkout reservations, which are not tied to a warehouse until the
  order is placed. The summary is updated in the same transaction as the rows it sums.
- The storefront and the product page (specs/flow/view-a-product.md) show the variant's available stock
  from the summary: `on_hand − committed − held` across all warehouses
  (decisions/inventory/domain-logic/available-is-on-hand-minus-reserved.md). They show "In stock",
  "Only N left" below 5 units, or "Out of stock"; never the per-warehouse figures.
- Units in transit between warehouses (specs/flow/transfer-stock.md) count in no warehouse's
  `on_hand` until received.
- Adding a warehouse adds rows, never columns.

## Alternatives

- **One stock number per variant.** Rejected: picking and allocation need to know where units are.
- **Show stock per warehouse on the storefront.** Rejected: it says nothing useful to @actor:customer,
  who receives the order from wherever it ships.
- **Compute the sum on every read.** Rejected: the product page is read far more than stock changes,
  and a summary row is what reservations lock against.

## Consequences

- Every stock change writes two rows, the warehouse row and the summary; a nightly job checks that the
  summary equals the sum and reports any difference.
- The storefront can say a variant is in stock while no single warehouse has the full quantity
  ordered; the order then ships in parts (decisions/orders/domain-logic/split-shipments.md).
