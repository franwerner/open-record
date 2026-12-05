---
title: Maximum quantity per order
description: The most units of one variant and of one order a customer can buy at once.
status: accepted
components: [cart, checkout]
body-hash: bac609ed08b674171e30c0fc1dfff5a1ba125ceb52ad340df4ebfb204a41bb79
---

## Purpose

Limit how many units one order may hold, per variant and in total, so stock is not bought up by one
buyer and orders stay within what a parcel and the warehouse handle.

## Rule

- One order may hold at most 10 units of one variant.
- @actor:merchant may set a lower limit for a variant, from 1 to 10, such as 2 for a limited edition;
  the lower limit replaces 10 for that variant.
- One order may hold at most 50 units in total, across all its lines.
- The limits apply per order, to @actor:customer and @actor:guest alike; they do not count earlier
  orders.
- The cart enforces them on add to cart, on quantity changes, on moving a saved item back and on the
  merge at login; checkout enforces them again when the order is placed.
- A cart never holds more than the limits allow: a change that would exceed them is reduced to the
  limit or refused, with the message saying which limit applied.
- Saved-for-later items do not count toward either limit.

## Scenarios

### Scenario: Per-variant limit

- **GIVEN** a cart with 8 units of a variant whose limit is 10
- **WHEN** @actor:customer adds 5 more
- **THEN** the line has 10 units and the storefront shows "You can order at most 10 of this item"

### Scenario: Lower limit set for a variant

- **GIVEN** a variant limited to 2 by @actor:merchant
- **WHEN** @actor:customer adds 3 units
- **THEN** the line has 2 units and the storefront shows "You can order at most 2 of this item"

### Scenario: Order total limit

- **GIVEN** a cart holding 48 units across several lines
- **WHEN** @actor:customer adds 3 units of another variant
- **THEN** nothing is added and the storefront shows "An order can hold at most 50 items"

### Scenario: Checked again at place order

- **GIVEN** a request to place an order with 12 units of one variant, sent directly to the API
- **WHEN** checkout validates it
- **THEN** the order is refused with the code `quantity_limit_exceeded`
