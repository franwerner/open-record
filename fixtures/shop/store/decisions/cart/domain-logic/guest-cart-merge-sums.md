---
title: Merging carts sums quantities
description: When a guest cart merges into an account cart, quantities of the same variant are added up, capped by the maximum per order.
status: accepted
serves: [specs/flow/merge-guest-cart-on-login.md]
body-hash: c5e6c9888afa8db09bcc4dade2afae21ddca549d8cf6de1d0e1d4afdc19e3925
---

## Context

A shopper often fills a cart as @actor:guest and logs in at checkout, when an account cart with older
items may already exist from another device. Replacing the account cart lost items a shopper had chosen
on their phone; keeping the account cart and discarding the anonymous one lost what was just chosen.
Both happened in tests with real users, and both were reported as bugs.

## Decision

When a cart built as @actor:guest merges into the account cart on login, every line is kept and the
quantities of the same variant are added up, capped by the maximum per order.

- Lines are matched by `variant_id`; a variant present in both carts gets the sum of the two
  quantities.
- The sum is capped at the per-variant limit of `specs/rule/max-quantity-per-order.md` (10 units, or the
  lower limit @actor:merchant set on the variant); a capped line is flagged so the storefront shows
  "Quantity reduced to 10, the most you can order".
- If adding the anonymous lines would exceed the 50 units an order may hold, lines are added in the order
  they were last changed until the limit, and the rest go to the saved-for-later list.
- Coupons of both carts are re-evaluated together under `specs/rule/coupon-stacking.md`; a coupon that no
  longer fits is dropped with a notice.
- Saved-for-later items are merged without duplicates.
- The anonymous cart is marked `merged`, its cookie is cleared, and the account cart's TTL is reset.

## Alternatives

- **The anonymous cart replaces the account cart.** Rejected: silently loses items saved earlier.
- **Keep the larger of the two quantities.** Rejected: a shopper who added two more of something
  expects to see them.
- **Ask the shopper which cart to keep.** Rejected: an extra step at the worst moment, the start of
  checkout.

## Consequences

- No line is ever lost on login; at worst it moves to the saved list.
- A shopper can end up with more units than intended, and sees it flagged before paying.
- Merging is a write to two carts and is done atomically in one Redis transaction.
