---
title: Adding to cart reserves nothing
description: Stock is not reserved when an item is added to a cart; it is reserved only when checkout starts.
status: accepted
serves: [specs/flow/add-to-cart.md]
depends-on: [decisions/inventory/domain-logic/reservations-expire.md]
body-hash: 1fe12221ae1ab233b271f5aafee8f6e5f2dd3326c189c54782aba248311f52fe
---

## Context

About 70% of carts are never checked out, and many sit untouched for days. When the first prototype
reserved stock on add to cart, popular variants showed "out of stock" while most of their units sat in
abandoned carts, and the reservation cleanup became the largest job in the system. Checkout already has
to reserve stock to prevent overselling (`decisions/checkout/domain-logic/reservation-at-checkout-start.md`).

## Decision

Stock is not reserved when an item is added to a cart; it is reserved only when checkout starts, for 15
minutes (`decisions/inventory/domain-logic/reservations-expire.md`).

- Adding to a cart checks that the variant has available stock at that moment and refuses an out-of-stock
  variant, since the store takes no backorders; it does not hold any unit.
- Every cart read shows each line's current availability (`in_stock`, `low_stock`, `out_of_stock`) from
  the storefront read model.
- A line whose variant has fewer available units than its quantity is flagged `insufficient_stock`
  with the available count, and checkout refuses to start until it is fixed.
- The reservation made at checkout start is the first and only hold on stock; if it fails for a line,
  checkout answers which lines and how many units are available.

## Alternatives

- **Reserve on add to cart, with a long expiry.** Rejected: hides stock from buyers for days.
- **Reserve on add to cart for a short time (15 minutes).** Rejected: carts outlive that easily, so the
  reservation would expire anyway, at the cost of a job and a stock write on every add.
- **Never reserve, check only when placing the order.** Rejected: two buyers could pay for the last
  unit; that is the checkout's concern, and it does reserve.

## Consequences

- Stock shown on the storefront reflects real buyers in checkout, not browsing.
- A shopper can find at checkout that an item in the cart sold out meanwhile; the cart warns as early as
  the next read.
- Adding to cart writes only to Redis, never to the inventory tables.
