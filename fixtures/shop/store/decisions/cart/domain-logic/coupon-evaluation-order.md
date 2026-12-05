---
title: Coupons are evaluated in a fixed order
description: Line discounts apply before order discounts, and percentage before fixed amounts.
status: accepted
serves: [specs/flow/apply-a-coupon.md, specs/rule/coupon-stacking.md]
body-hash: bd9a2ead5de652f12653a79fcecb8aa1d4865915b085dda3152c35f45483914b
---

## Context

A cart can carry up to two coupons (`specs/rule/coupon-stacking.md`), and coupons differ in scope and
kind: 20% off the Shoes category, 10 EUR off orders over 100 EUR, 15% off the whole order. Applied in a
different order, the same coupons give different totals: 10 EUR off then 15% off 120 EUR is 93.50 EUR,
15% off then 10 EUR off is 92.00 EUR. Support received complaints that the same cart showed different
totals after removing and re-adding a coupon.

## Decision

Coupons are evaluated in one fixed order, independent of the order they were entered in.

1. Line discounts (scoped to products, variants or categories) apply before order discounts.
2. Within each scope, percentage discounts apply before fixed-amount discounts.
3. A percentage applies to the amount left after the previous steps.
4. A fixed order discount is spread over the lines in proportion to their discounted amounts, rounded as
   `specs/rule/money-rounding.md` says, so refunds of one line can return its share.
5. No discount takes a line below zero; the unused part of a fixed discount is lost, not carried over.
6. Order-level minimums (such as "orders over 100 EUR") are checked against the subtotal after line
   discounts.

The same evaluation runs on every cart read and again when the order is placed, so the cart and the
order always agree. The order of steps is not configurable by @actor:merchant.

## Alternatives

- **Apply in the order entered.** Rejected: totals depend on how a shopper typed codes in, which support
  cannot explain.
- **Pick the order that is best for the shopper.** Rejected: needs trying every permutation, and the
  result is hard to predict for @actor:merchant setting up promotions.
- **Fixed amounts before percentages.** Rejected: gives a larger total discount, which @actor:merchant
  did not want to be the default.

## Consequences

- The same coupons on the same cart always give the same total.
- @actor:merchant, designing a promotion, can compute its effect by hand from these steps.
- Spreading order discounts over lines makes the per-line amounts on the order slightly irregular, but
  partial refunds stay exact.
