---
title: Update cart quantity
description: A customer changes or removes a line of their cart.
status: accepted
components: [cart]
initiated-by: [customer]
body-hash: 7b66dae452f1fee7ec7131baa8db1b4433818dfc93e37bf135efe13463596d6d
---

## Purpose

@actor:customer changes how many units of a line the cart holds, or removes the line, and sees the totals
follow at once.

## Main flow

1. @actor:customer opens the cart page.
2. The storefront shows each line with its current price, quantity, availability and line total, and
   the totals breakdown.
3. @actor:customer changes a line's quantity with the selector, or presses "Remove".
4. The cart component validates the new quantity against `specs/rule/max-quantity-per-order.md`.
5. The cart component saves the line, or deletes it when the quantity is 0 or "Remove" was pressed, and
   resets the cart's TTL to 30 days.
6. The cart component re-evaluates coupons and recomputes the totals.
7. The storefront shows the new line, the new totals, and any coupon that no longer applies.

## Branches

- **[5] The last line is removed** → the cart is empty and shows "Your cart is empty"; it keeps its
  saved-for-later items.
- **[6] A coupon's minimum is no longer met** → the coupon stays on the cart, gives no discount, and the
  storefront shows "Add 12.50 EUR more to use SUMMER10".

## Errors facing the actor

- A quantity above the available stock: the line is flagged "Only 3 available" and keeps the requested
  quantity until changed; checkout cannot start.
- A quantity above 10, or a total above 50 units: "You can order at most 10 of this item" or "An order
  can hold at most 50 items", and the previous quantity is kept.

## Scenarios

### Scenario: Increasing a quantity

- **GIVEN** a line of 1 unit at 20.00 EUR
- **WHEN** @actor:customer sets the quantity to 3
- **THEN** the line total is 60.00 EUR and the subtotal grows by 40.00 EUR

### Scenario: Removing a line

- **GIVEN** a cart with two lines
- **WHEN** @actor:customer removes one
- **THEN** the cart has one line and the totals no longer include the removed one

### Scenario: Coupon minimum no longer met

- **GIVEN** a cart of 110.00 EUR with coupon SUMMER10 requiring 100.00 EUR
- **WHEN** @actor:customer lowers a quantity so the subtotal is 87.50 EUR
- **THEN** the discount is 0 and the storefront shows "Add 12.50 EUR more to use SUMMER10"
