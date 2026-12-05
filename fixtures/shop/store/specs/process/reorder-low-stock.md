---
title: Reorder low stock
description: Variants whose available stock falls below their reorder point are reported to the merchant.
status: accepted
components: [inventory]
initiated-by: [scheduler]
body-hash: 322b8fc20b8a5fcb4232912ca2de8155ba382dad6bd66e07917e4665d8c50b58
---

## Purpose

@actor:merchant learns every morning which variants have fallen to or below their reorder point, with
enough figures to decide what to buy (decisions/inventory/domain-logic/reorder-points.md). Nothing is
ever purchased automatically.

## Trigger

@actor:scheduler starts the job every day at 05:30 store time, before the daily report to
@actor:merchant is sent.

## Main flow

1. The job selects every variant that has a reorder point above 0 and is not archived.
2. For each, the job reads `available` summed across warehouses
   (decisions/inventory/domain-logic/available-is-on-hand-minus-reserved.md).
3. The job keeps the variants whose available stock is at or below their reorder point.
4. For each kept variant, the job computes units sold in the last 30 days and the days of cover left at
   that rate.
5. The job marks as "new" the variants that were not on the previous day's list.
6. The job publishes `stock.low` with the list, stores it in the back office's low-stock page, and the
   daily report includes it as its low-stock section.

## Edge cases

- A variant with no sales in 30 days shows its days of cover as "no recent sales".
- A variant listed yesterday and restocked since is simply absent from today's list.
- If the job fails, the daily report says the low-stock list is unavailable rather than showing an
  empty one.

## Scenarios

### Scenario: Variant below its reorder point is listed

- **GIVEN** a variant with reorder point 20 and 14 units available, having sold 60 in 30 days
- **WHEN** the job runs
- **THEN** the list shows it with 14 available and 7 days of cover

### Scenario: Variant without a reorder point is never listed

- **GIVEN** a variant with no reorder point and 0 units available
- **WHEN** the job runs
- **THEN** it is not on the list

### Scenario: Held stock counts against availability

- **GIVEN** a variant with reorder point 10, 12 on hand and 3 held by checkouts
- **WHEN** the job runs
- **THEN** it is listed with 9 available
