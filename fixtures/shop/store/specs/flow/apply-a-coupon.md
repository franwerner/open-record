---
title: Apply a coupon
description: A customer enters a coupon code and sees the discount in the cart totals, or why it does not apply.
status: accepted
components: [cart]
initiated-by: [customer]
body-hash: 017eda7c74b36c1037ee742930651821beb5d3c3625145ebf6f1d1a34042d5fa
---

## Purpose

@actor:customer enters a coupon code and sees the discount in the cart totals, or a clear reason why it
does not apply.

## Main flow

1. @actor:customer types a code on the cart page and presses "Apply".
2. The cart component normalises the code to upper case without surrounding spaces.
3. The cart component looks the coupon up and checks it is `active` (`specs/lifecycle/coupon-lifecycle.md`).
4. The cart component checks the coupon's conditions: minimum subtotal, eligible products or categories,
   currency, and use limit per account.
5. The cart component checks the coupon can stack with those already on the cart
   (`specs/rule/coupon-stacking.md`).
6. The cart component adds the code to the cart and evaluates all coupons in the fixed order of
   `decisions/cart/domain-logic/coupon-evaluation-order.md`.
7. The storefront shows the discount as its own line in the totals, with the coupon's label.

## Branches

- **[4] The minimum subtotal is not met** → the code is kept on the cart with no discount and the
  message "Add 12.50 EUR more to use SUMMER10".
- **[5] The cart already has a coupon of the same scope** → the new code is refused with "Only one
  product coupon and one order coupon can be combined".

## Errors facing the actor

- Unknown code: "This code is not valid".
- Coupon `expired`, `exhausted` or `disabled`: "This code has expired".
- Use limit per account reached: "You have already used this code".

## Scenarios

### Scenario: Percentage coupon applied

- **GIVEN** a cart with a subtotal of 80.00 EUR and an active coupon WELCOME15 for 15% off the order
- **WHEN** @actor:customer applies "welcome15 "
- **THEN** the totals show a discount line of 12.00 EUR and a total before shipping of 68.00 EUR

### Scenario: Expired coupon

- **GIVEN** a coupon whose end date has passed
- **WHEN** @actor:customer applies it
- **THEN** nothing changes in the totals and the storefront shows "This code has expired"

### Scenario: Two order coupons do not stack

- **GIVEN** a cart with the order coupon WELCOME15
- **WHEN** @actor:customer applies the order coupon SAVE10
- **THEN** SAVE10 is refused and WELCOME15 stays
