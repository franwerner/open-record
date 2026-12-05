---
title: Transfer stock between warehouses
description: Warehouse staff move units from one warehouse to another, in transit until received.
status: accepted
components: [inventory]
initiated-by: [warehouse-staff]
body-hash: 1a9ab74d1b3af7383d178a4b51bb7e8121b135fc8dcfa3436c0991df2cabf9c0
---

## Purpose

@actor:warehouse-staff move units from one warehouse to another to rebalance stock; the units leave the
sending warehouse's stock at dispatch and count nowhere until the receiving warehouse scans them in.

## Main flow

1. @actor:warehouse-staff at the sending warehouse create a transfer on the scanner, choosing the
   receiving warehouse.
2. @actor:warehouse-staff scan each unit packed for the transfer.
3. The inventory module checks that the units are available in the sending warehouse, not only on hand.
4. @actor:warehouse-staff confirm the dispatch; the transfer becomes `in-transit`.
5. The inventory module records a `transfer_out` movement per variant and decreases `on_hand` in the
   sending warehouse and in the variant's summary.
6. @actor:warehouse-staff at the receiving warehouse open the transfer by its number and scan the units
   that arrived.
7. The inventory module records a `transfer_in` movement per variant, increases `on_hand` there and in
   the summary, and marks the transfer `received`.

## Branches

- **[3] Some units are committed to placed orders** → only the available units can be added; the
  scanner shows the limit.
- **[6] Fewer units arrive than were sent** → the transfer is `received_with_shortage`, and the missing
  units are recorded as a `write_off` with reason `lost_in_transfer`.

## Edge cases

- Units in transit are in no warehouse, so a transfer lowers the storefront's available stock until it
  is received; a transfer that takes days shows less stock for those days.

## Scenarios

### Scenario: Transfer received in full

- **GIVEN** 30 units on hand in Leipzig and 0 in Manchester
- **WHEN** @actor:warehouse-staff send 12 to Manchester and the receiving staff scan all 12
- **THEN** Leipzig has 18, Manchester has 12, and both movements reference the same transfer

### Scenario: Committed units cannot be transferred

- **GIVEN** 10 units on hand in Rotterdam, 7 committed to placed orders
- **WHEN** @actor:warehouse-staff try to add 5 units to a transfer
- **THEN** only 3 can be added

### Scenario: Shortage on arrival

- **GIVEN** a transfer of 12 units in transit
- **WHEN** the receiving warehouse scans 11
- **THEN** 11 units are added there and 1 is written off as `lost_in_transfer`
