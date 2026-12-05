---
title: Reservations expire after 15 minutes
description: A stock reservation holds units for 15 minutes and is released by a job if checkout does not complete.
status: accepted
serves: [specs/lifecycle/stock-reservation.md, specs/process/release-expired-reservations.md]
body-hash: 9beb56f0850b13ad93a812d95e8e6dc80540ad56493cb67e5eb3c4b2c5b93717
---

## Context

Stock is reserved when checkout starts (decisions/checkout/domain-logic/reservation-at-checkout-start.md),
so that @actor:customer who is entering an address and paying does not lose the item to someone faster.
Adding to a cart reserves nothing (decisions/cart/domain-logic/no-reservation-in-cart.md). But most
checkouts that start are not completed: about 45% are abandoned, and a reservation that never ends hides
sellable stock. A median checkout takes 4 minutes and the 95th percentile 11 minutes.

## Decision

A stock reservation holds units for 15 minutes from the moment checkout starts, and is released by a job
if checkout has not completed by then.

- A reservation is one row per checkout and variant, with the quantity, `status = held` and
  `expires_at = created_at + 15 minutes`. Its units count in the variant's `held` total.
- Placing the order commits the reservation: its status becomes `committed`, its units move from `held`
  to `committed` on the warehouses chosen by allocation, and it no longer expires.
- Returning to checkout within the 15 minutes reuses the reservation, adjusting quantities if the cart
  changed; the expiry is not extended. After expiry, checkout reserves again from what is available.
- @actor:scheduler runs specs/process/release-expired-reservations.md every minute; it marks held
  reservations past `expires_at` as `expired` and returns their units. Stock may therefore stay held for
  up to 16 minutes.
- A checkout that tries to place an order with an expired reservation reserves again; if the stock is
  gone, placing is refused with `out_of_stock` for the affected lines.
- The states are those of specs/lifecycle/stock-reservation.md.

## Alternatives

- **Reserve on add to cart.** Rejected: carts live 30 days, and stock would be held by carts that never
  check out.
- **30 minutes.** Rejected: twice as long for popular items to be hidden, for checkouts that the 95th
  percentile completes in 11 minutes.
- **No reservation; check stock only when placing.** Rejected: @actor:customer could pay attention for
  ten minutes and lose the item at the last step.

## Consequences

- In a flash sale, up to 15 minutes of abandoned checkouts can make a variant look sold out before it is.
- The release job is part of the stock path: if it stops, held stock grows until it runs again.
