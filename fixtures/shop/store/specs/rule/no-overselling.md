---
title: No overselling
description: An order is never placed for more units than are available.
status: accepted
components: [inventory, checkout]
body-hash: 43098ffcaf5301f0a41d59411d931490736aada42dba12fb2e949a7b1c624b40
---

## Purpose

An order is never placed, edited or reserved for more units of a variant than are available, so no
@actor:customer pays for an item the store cannot ship. There are no backorders
(decisions/inventory/domain-logic/no-backorders.md).

## Rule

- `available = on_hand − committed − held`, per variant across all warehouses, and it never goes below 0
  through a reservation, an order or an edit.
- Starting checkout reserves the cart's quantities only if each is available; placing the order commits
  them only if the reservation is still held or the units are available again.
- The check and the write are one conditional update on the variant's stock row
  (decisions/inventory/runtime/optimistic-stock-updates.md), so two buyers of the last unit cannot both
  succeed.
- A shortfall answers `out_of_stock` with the variant and the quantity still available; nothing is
  reserved or committed for the order.
- Only a physical count may bring on-hand below committed units; the orders affected are then listed
  for @actor:merchant, and the variant is out of stock until it recovers.

## Scenarios

### Scenario: Last unit, two buyers

- **GIVEN** a variant with 1 unit available
- **WHEN** two checkouts try to reserve it in the same second
- **THEN** one reservation succeeds and the other checkout gets `out_of_stock`

### Scenario: Quantity above availability

- **GIVEN** a variant with 3 units available
- **WHEN** @actor:customer starts checkout with 5 in the cart
- **THEN** checkout is refused with `out_of_stock` stating that 3 are available, and nothing is reserved

### Scenario: Held units are not sellable

- **GIVEN** a variant with 4 on hand, 1 committed and 3 held by another checkout
- **WHEN** @actor:customer tries to reserve 1 unit
- **THEN** the reservation is refused with `out_of_stock`
