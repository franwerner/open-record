---
title: Cart prices are recomputed on every read
description: A cart line keeps the variant and quantity only; its price is read from the catalog every time the cart is shown.
status: accepted
serves: [specs/flow/add-to-cart.md]
body-hash: e92a03500a2600be7de24c766daf73b081bbfdc15bf27ae8a8c4dbfeefa1f9df
---

## Context

A cart can live for 30 days, and prices change during that time: scheduled sales start and end, the
@actor:merchant corrects a price, a currency conversion rate is refreshed. A cart that stored the price at the
moment of adding showed @actor:customer a price that no longer existed, and checkout then had to either
honour a stale price or surprise the shopper with a different total at the last step.

## Decision

A cart line keeps only the variant id and the quantity; its price is read from the catalog every time the
cart is shown.

- On every cart read, the cart component asks the catalog's pricing interface for the current price of
  each line's variant in the cart's currency, then applies coupons and computes the totals
  (`decisions/cart/contracts/totals-breakdown.md`).
- The cart also remembers the unit price it last showed for each line; when the new price differs, the
  response marks the line with `price_changed` and both amounts, and the storefront shows "The price of
  this item has changed".
- A line whose variant is no longer published or is disabled is returned with `available: false` and no
  price, and is excluded from totals; checkout refuses to start while such a line remains.
- Checkout reads prices the same way when it starts, and the order copies the prices it was placed at.
- The cart never stores a total.

## Alternatives

- **Store the price when the item is added.** Rejected: stale prices for up to 30 days, and a second
  source of truth for what something costs.
- **Store the price and refresh it with a job on price events.** Rejected: thousands of carts touched for
  each price change, and still a window of staleness.
- **Honour the price at add time for a grace period.** Rejected: a promise @actor:merchant did not make,
  and a way to keep an expired sale price.

## Consequences

- What @actor:customer sees in the cart is what checkout will charge, unless the price changes between
  the two.
- Every cart read costs one batch call to the catalog, served from the storefront read model in about
  3 ms for 20 lines.
- A sale ending while an item sits in the cart raises its price, and the line says so.
