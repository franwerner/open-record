---
title: Every stock change is a movement
description: Stock changes are recorded as movements with a reason, and the on-hand count can be rebuilt from them.
status: accepted
serves: [specs/flow/adjust-stock-count.md, specs/flow/receive-stock.md, specs/flow/transfer-stock.md]
body-hash: e8e6f793012ade93255d9a216a8af277b8e6cc27f2ceeec275cb941a08c82814
---

## Context

The on-hand count changes for many reasons: deliveries received, parcels shipped, physical counts,
transfers, returns put back on the shelf, damage. In the prototype each of them simply overwrote
`on_hand`, and when a count was wrong nobody could tell whether a delivery had been entered twice, a
shipment missed, or units stolen. @actor:merchant needs to explain every unit for the year-end stock
valuation.

## Decision

Every change to on-hand stock is recorded as a movement, and the on-hand count is the sum of the
movements of its variant and warehouse.

- `stock_movements` is append-only: variant, warehouse, signed quantity, reason, reference, the person
  or job that made it, and the time. Rows are never updated or deleted; a mistake is corrected by a new
  movement with the opposite sign.
- Reasons: `receipt` (a delivery, with the supplier reference), `shipment` (the shipment id),
  `adjustment` (a count, with a note), `transfer_out` and `transfer_in` (the transfer id),
  `return_restock` (the return id), `write_off` (damaged or lost, with a note).
- The movement and the change to `stock_levels.on_hand` are written in the same transaction, so the
  stored count and the ledger cannot disagree.
- Reservations and commitments are not movements: they do not change what is on the shelf.
- A nightly job rebuilds `on_hand` from the ledger for every variant and warehouse and compares it with
  the stored value; any difference is logged as an error and reported to the on-call engineer.
- Movements are kept for seven years, like the orders they reference.

## Alternatives

- **Overwrite the count and keep an audit log.** Rejected: an audit log records that a value changed,
  not the business reason, and cannot rebuild the count.
- **Store only movements and compute on hand when read.** Rejected: every availability check would sum
  thousands of rows; the stored count is a cache the ledger can always rebuild.

## Consequences

- The ledger grows by about one movement per order line shipped plus receipts and counts, roughly
  two million rows a year.
- Every stock-changing feature has to choose a reason; an unknown reason is refused.
- Stock discrepancies (decisions/inventory/observability/stock-discrepancy-report.md) can be traced to
  the movements behind them.
