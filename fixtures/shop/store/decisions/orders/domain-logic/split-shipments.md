---
title: An order may ship in several parcels
description: An order whose items come from different warehouses ships as several shipments, each tracked on its own.
status: accepted
serves: [specs/lifecycle/shipment-status.md, specs/flow/pick-and-pack-an-order.md]
body-hash: 13f590177cee8309afec5e3ceb6384dad6f64d5767eeb0720993cd17d56b7931
---

## Context

Stock is kept in three warehouses (decisions/inventory/data/stock-per-warehouse.md), and each order line
is allocated to the nearest warehouse that has it
(decisions/inventory/domain-logic/nearest-warehouse-first.md). About 8% of orders end up with lines in
two warehouses. Holding the faster parcel until the other warehouse sends its items to it would add two
to four days and a transfer cost, while the card is only captured on shipment
(decisions/payments/domain-logic/authorise-then-capture.md).

## Decision

An order whose lines are allocated to more than one warehouse ships as one shipment per warehouse, each
picked, packed, labelled and tracked on its own.

- The split is fixed by allocation when the order is placed: one shipment per warehouse, each with its
  lines and quantities. A line split across two warehouses appears in both, with its quantities. Each
  shipment gets its label when its parcel is packed.
- Each shipment follows specs/lifecycle/shipment-status.md independently and has its own @actor:carrier
  tracking number.
- When a shipment is handed over, orders publishes `shipment.dispatched` with the shipment's
  amount: its lines' totals, and the order's shipping charge on the first shipment only. Payments
  captures that amount from the authorisation.
- The order is `partially-shipped` while some shipments are handed over and others are not, `shipped`
  when all are, and `delivered` when all are delivered.
- @actor:customer is charged one shipping price per order, whatever the number of parcels; the extra
  label is the store's cost.
- The return window runs per shipment, from its own delivery date.

## Alternatives

- **Consolidate in one warehouse before shipping.** Rejected: two to four days slower and a transfer per
  order, for a minority of orders.
- **Allocate the whole order to one warehouse that has everything.** Rejected: often there is none, and
  when there is, it may be far from the address. It stays the tie-breaker in allocation.
- **Charge shipping per parcel.** Rejected: @actor:customer did not choose the split.

## Consequences

- The order page and emails must show several tracking links for one order.
- Payments makes partial captures; one order can have up to three captures.
- Shipping cost for split orders is about 1.6 times that of a single parcel, absorbed by the store.
