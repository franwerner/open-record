---
title: Coupon stacking
description: How many coupons can apply to one cart and in which order.
status: accepted
components: [cart]
body-hash: 130bdb0061d691e8b4696235bdb0f5f5fd993f47ed60ddf47a9714376f93ace8
---

## Purpose

Fix how many coupons one cart can carry and which combine, so a shopper and @actor:merchant can predict
the discount of any set of codes.

## Rule

- A cart carries at most 2 coupons: at most one line coupon (scoped to products, variants or
  categories) and at most one order coupon (scoped to the whole order).
- A coupon marked `exclusive` by @actor:merchant combines with no other coupon: applying it to a cart
  that has another coupon is refused, and so is adding a coupon to a cart that has it.
- Coupons apply to merchandise only; they never reduce shipping or tax.
- Applied coupons are evaluated in the fixed order of
  `decisions/cart/domain-logic/coupon-evaluation-order.md`: line before order, percentage before fixed.
- A coupon that is on the cart but whose condition is not met (such as a minimum subtotal) stays on the
  cart, counts toward the limit of 2, and gives a discount of 0 until its condition is met.
- When carts merge on login, the stacking rule is applied to the union of their coupons; the coupon
  added most recently is kept when two of the same scope conflict.
- The rule is enforced when a code is applied, on every cart read, and again when the order is placed.

## Scenarios

### Scenario: One line and one order coupon combine

- **GIVEN** a cart with the line coupon SHOES20 (20% off Shoes)
- **WHEN** @actor:customer applies the order coupon SAVE10 (10.00 EUR off)
- **THEN** both coupons apply, SHOES20 first

### Scenario: Two order coupons are refused

- **GIVEN** a cart with the order coupon SAVE10
- **WHEN** @actor:customer applies the order coupon WELCOME15
- **THEN** WELCOME15 is refused with "Only one product coupon and one order coupon can be combined"

### Scenario: Exclusive coupon stands alone

- **GIVEN** a cart with the line coupon SHOES20
- **WHEN** @actor:customer applies the exclusive coupon VIP30
- **THEN** VIP30 is refused with "This code cannot be combined with other codes"
