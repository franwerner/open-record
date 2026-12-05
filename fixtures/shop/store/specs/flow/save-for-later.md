---
title: Save for later
description: A customer moves a cart line to a saved list that does not count toward checkout.
status: accepted
components: [cart]
initiated-by: [customer]
body-hash: dd3c310f928dfcfb1abc5825c473ecf39b8201facc9a7b785c565c3ce8f54dda
---

## Purpose

@actor:customer moves a cart line out of the way to a saved list, which does not count toward totals or
checkout, and can move it back later.

## Main flow

1. @actor:customer presses "Save for later" on a cart line.
2. The cart component moves the variant and quantity from the cart's lines to its saved list.
3. The cart component recomputes the totals without that line and resets the cart's TTL to 30 days.
4. The storefront shows the line under "Saved for later", with its current price and availability.
5. @actor:customer presses "Move to cart" on a saved item.
6. The cart component moves it back to the lines, applying `specs/rule/max-quantity-per-order.md`.
7. The storefront shows it in the cart and updates the totals.

## Branches

- **[5] The saved variant is out of stock** → "Move to cart" is disabled and the item shows "Out of stock".
- **[6] The cart already has a line of that variant** → the quantities are added up, capped at 10.

## Edge cases

- The saved list holds at most 50 items; saving a 51st is refused with "Your saved list is full".
- Saved items live in the cart and expire with it after 30 days without any change.
- Saved items are never reserved, never priced into totals, and never sent to checkout.
- A saved item whose product is unpublished shows "No longer available" and can only be removed.

## Scenarios

### Scenario: Saved line leaves the totals

- **GIVEN** a cart with lines of 30.00 EUR and 20.00 EUR
- **WHEN** @actor:customer saves the 20.00 EUR line for later
- **THEN** the subtotal is 30.00 EUR and the line is listed under "Saved for later"

### Scenario: Moving back to the cart

- **GIVEN** a saved item that is in stock
- **WHEN** @actor:customer moves it to the cart
- **THEN** it is a cart line again and the totals include it

### Scenario: Checkout ignores saved items

- **GIVEN** a cart with 1 line and 2 saved items
- **WHEN** @actor:customer starts checkout
- **THEN** only the 1 line is reserved and priced
