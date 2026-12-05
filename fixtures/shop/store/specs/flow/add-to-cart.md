---
title: Add to cart
description: A customer or guest adds a variant to their cart.
status: accepted
components: [cart, catalog]
initiated-by: [customer]
body-hash: 8fbe7c3215b7678d342036c7a915bb35396d0d6eae39a17fa49307db0cd11c0e
---

## Purpose

@actor:customer, or @actor:guest without an account, puts a chosen variant and quantity in their cart to
buy it later; nothing is reserved until checkout starts.

## Main flow

1. @actor:customer picks a variant and a quantity on a product page and presses "Add to cart".
2. The cart component finds the cart: by account id when logged in, otherwise by the signed `sf_cart`
   cookie, creating a new cart when there is none.
3. The cart component asks the catalog whether the variant is published and enabled, and asks for its
   availability.
4. The cart component adds a line with the variant id and quantity, or adds the quantity to an existing
   line of the same variant.
5. The cart component checks the line against `specs/rule/max-quantity-per-order.md`.
6. The cart component saves the cart in Redis and resets its 30-day TTL.
7. The storefront shows the updated cart count and a summary with the line's current price.

## Branches

- **[5] The quantity would exceed the per-variant limit** → the line is set to the limit and the
  storefront shows "You can order at most 10 of this item".

## Errors facing the actor

- The variant is out of stock: "This item is out of stock", nothing is added.
- The variant is not published or is disabled: "This item is no longer available", nothing is added.
- The quantity is not a whole number from 1 to 10: "Choose a quantity from 1 to 10".

## Scenarios

### Scenario: First item without an account

- **GIVEN** @actor:guest with no cart
- **WHEN** they add 2 units of an in-stock variant
- **THEN** a cart with one line of 2 units exists, the `sf_cart` cookie is set and no stock is reserved

### Scenario: Adding the same variant again

- **GIVEN** a cart with 3 units of a variant
- **WHEN** @actor:customer adds 2 more of it
- **THEN** the cart has one line of 5 units

### Scenario: Out of stock refused

- **GIVEN** a variant with no available stock
- **WHEN** @actor:customer adds it
- **THEN** nothing is added and the storefront shows "This item is out of stock"
