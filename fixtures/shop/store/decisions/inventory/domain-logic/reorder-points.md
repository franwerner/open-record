---
title: Each variant has a reorder point
description: A merchant-set reorder point per variant triggers a low-stock report, never an automatic purchase.
status: accepted
serves: [specs/process/reorder-low-stock.md]
body-hash: 1b6b39f91cdcdbda5c3fd5dd02ec787ea0ec3a53f5f4739bb2916e745769f52e
---

## Context

With no backorders (decisions/inventory/domain-logic/no-backorders.md), running out of a variant stops
its sales until new stock arrives, two to eight weeks later. @actor:merchant buys from about forty
suppliers by email and spreadsheet; there is no purchasing system to integrate with, and order
quantities depend on supplier minimums, price breaks and cash that the platform does not know.

## Decision

Each variant has a reorder point set by @actor:merchant: a number of units. When the variant's available
stock falls to or below it, the variant appears in a low-stock report. The platform never places a
purchase order itself.

- The reorder point is set per variant in the back office, or by CSV import. It defaults to empty,
  meaning the variant is never reported.
- It compares against `available` summed across warehouses, not per warehouse.
- Every morning @actor:scheduler runs specs/process/reorder-low-stock.md, which lists every variant at
  or below its reorder point, with available stock, on hand, units sold in the last 30 days and the days
  of cover left at that rate.
- The list is published as `stock.low`, shown in the back office, and sent as the low-stock section
  of the daily report to @actor:merchant every morning.
- A variant is listed every day while it stays low, marked "new" on the first day.
- Archived products and variants with a reorder point of 0 are never listed.

## Alternatives

- **Automatic purchase orders to suppliers.** Rejected: suppliers take orders by email, and quantities
  depend on terms the platform does not hold.
- **A global threshold for all variants.** Rejected: 5 units is a month of cover for one product and
  half a day for another.
- **Real-time alerts at every crossing.** Rejected: @actor:merchant reorders once a day at most.

## Consequences

- Reorder points have to be maintained by @actor:merchant; variants without one are never reported.
- A sudden spike can sell out a variant between two daily reports.
