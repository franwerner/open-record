---
title: The nearest warehouse with stock ships
description: An order line is allocated to the warehouse nearest to the address that has the stock.
status: accepted
serves: [specs/flow/pick-and-pack-an-order.md]
body-hash: 06aa7403b952d1c091b323c76dd0a4be3550ace20cdd3d3a9c512c3e3a84cdbb
---

## Context

With three warehouses (decisions/inventory/data/stock-per-warehouse.md) in the Netherlands, Germany and
the United Kingdom, where an order line ships from decides delivery time, shipping cost and, for the
United Kingdom, customs. Allocating everything from the largest warehouse made a third of orders to
the United Kingdom cross a customs border, adding two days and a declaration.

## Decision

When an order is placed, each order line is allocated to the warehouse nearest to the shipping address
that has enough available stock for it.

- Distance is the great-circle distance from the warehouse to the centroid of the shipping address's
  postal code, with an added penalty of 1,000 km for crossing a customs border.
- Lines are allocated one by one in the order's line order. Ties within 50 km go to the warehouse that
  already has other lines of the order, to avoid an extra parcel.
- If no single warehouse has the whole quantity of a line, the line is split: the nearest warehouse
  gives what it has, the next nearest the rest.
- Allocation commits the reservation's units to those warehouses
  (decisions/inventory/domain-logic/reservations-expire.md) in the same transaction as the order is
  placed. A warehouse changing its stock in between causes a retry
  (decisions/inventory/runtime/optimistic-stock-updates.md).
- Each warehouse in the allocation becomes one shipment (decisions/orders/domain-logic/split-shipments.md),
  and the order appears on that warehouse's pick list (specs/flow/pick-and-pack-an-order.md).
- A warehouse can be paused by @actor:merchant, for example during a stock count; a paused warehouse is
  skipped by allocation.
- Allocation is not revisited after placing, except when @actor:support-agent edits the order.

## Alternatives

- **Minimise the number of parcels first.** Rejected: it routes orders through far warehouses to save
  one label, adding days of delivery.
- **Cheapest @actor:carrier rate first.** Rejected: rates would have to be quoted for every warehouse at
  placing, and the cheapest is usually the nearest anyway.

## Consequences

- Allocation needs a postal-code centroid table per shipping country, updated yearly.
- About 8% of orders are split between warehouses.
