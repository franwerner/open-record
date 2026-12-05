---
title: Available stock is on hand minus reserved
description: What can be sold is the on-hand count minus active reservations, never the on-hand count alone.
status: accepted
serves: [specs/rule/no-overselling.md]
body-hash: 41737a5c127148e9684c9ddf26d67b963627b365722c928f382b4d8ca4971605
---

## Context

"How many can be sold" was answered three ways in the prototype: the product page used the on-hand
count, checkout subtracted reservations, and the low-stock report used on-hand minus open orders. A
variant with 3 units on the shelf, 2 in a checkout and 1 in a placed order showed "3 in stock" while
only 0 could be sold, and @actor:customer reached the last step of checkout to be told it was gone.
Units are on the shelf until they ship, long after they stopped being sellable.

## Decision

Available stock is on hand minus active reservations, and it is the only number used to decide whether
something can be sold:

`available = on_hand − committed − held`

- `on_hand`: units physically in the warehouses and sellable; units in transit, damaged or quarantined
  are not on hand.
- `held`: units in reservations of checkouts in progress, not yet expired
  (decisions/inventory/domain-logic/reservations-expire.md).
- `committed`: units of placed orders not yet shipped. When the parcel ships, `on_hand` and `committed`
  both decrease by the shipped quantity, so `available` does not change.
- The figure is computed per variant from `stock_summary`, and per warehouse from `stock_levels` for
  allocation, where `held` is zero because held units are not yet tied to a warehouse.
- `available` is never negative. A stock adjustment that would make it negative is still recorded,
  because the count is a fact, and the variant shows as out of stock until it recovers; orders already
  committed beyond the new count are listed for @actor:merchant.
- The product page, add to cart, checkout, the API and the low-stock report all read this one value.

## Alternatives

- **Use on hand alone.** Rejected: it is what showed stock that could not be bought.
- **Decrease on hand when an order is placed.** Rejected: on hand would no longer match the shelf, and
  every physical count would look like a discrepancy until orders shipped.

## Consequences

- Three numbers are kept instead of one, and every write must update the right ones.
- A physical count compares against `on_hand` only, which matches the shelf at any time.
- An abandoned checkout makes stock look lower for up to 15 minutes.
