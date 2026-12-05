---
title: Adjust a stock count
description: Warehouse staff correct the on-hand count after a physical count, with a reason.
status: accepted
components: [inventory]
initiated-by: [warehouse-staff]
body-hash: 684feda2de65723de48be602685d0acda1d8e62b4b35bc86a91b1bcb7de3d401
---

## Purpose

@actor:warehouse-staff correct the recorded on-hand count of a shelf after counting it, with a reason,
so the stock the store sells matches what is physically there.

## Main flow

1. @actor:warehouse-staff choose "Count" on the scanner and scan the shelf location.
2. The scanner lists the variants recorded at that location, without showing their recorded counts.
3. @actor:warehouse-staff scan or type the units counted for each variant.
4. The scanner shows the variants whose count differs from the recorded `on_hand`, with the difference.
5. @actor:warehouse-staff pick a reason for each difference (`miscount`, `damaged`, `theft`, `found`,
   `unknown`) and may add a note.
6. @actor:warehouse-staff confirm the count.
7. The inventory module records one `adjustment` movement per differing variant, with the count before
   and after, and sets `on_hand` to the counted value.
8. The scanner confirms the adjustment; variants whose difference exceeds 2% go into the weekly
   discrepancy report (decisions/inventory/observability/stock-discrepancy-report.md).

## Branches

- **[4] Every count matches** → the count is recorded with no movement.
- **[7] The new count is below the units committed to placed orders** → the adjustment is still
  recorded, the variant shows out of stock, and the affected orders are listed for @actor:merchant.

## Edge cases

- Units held by checkouts in progress are still on the shelf, so counting them is correct.
- A count of a location while a pick from it is in progress is refused with `location_busy`.

## Scenarios

### Scenario: Missing units are written down

- **GIVEN** a variant recorded with 40 units in Rotterdam
- **WHEN** @actor:warehouse-staff count 37 and pick reason `unknown`
- **THEN** an `adjustment` movement of −3 is recorded and `on_hand` is 37

### Scenario: Reason is required

- **GIVEN** a count that differs from the record
- **WHEN** @actor:warehouse-staff try to confirm without a reason
- **THEN** the scanner refuses with "Choose a reason for each difference"

### Scenario: Count below committed stock

- **GIVEN** a variant with 5 on hand and 4 committed to placed orders
- **WHEN** @actor:warehouse-staff count 2
- **THEN** `on_hand` is 2, the variant shows out of stock, and two orders are listed for review
