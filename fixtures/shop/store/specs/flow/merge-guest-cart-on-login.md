---
title: Merge the guest cart on login
description: "When a guest logs in, the cart built as a guest is merged into their account's cart."
status: accepted
components: [cart, accounts]
initiated-by: [customer]
body-hash: 396f8455c5dd622d3288c40910c2bfcab7c2a5e504a71a113094c6df54550fed
---

## Purpose

When @actor:customer logs in after shopping without an account, the cart built before login joins the
account's cart, so nothing chosen on either device is lost.

## Main flow

1. @actor:customer, holding an anonymous cart through the `sf_cart` cookie, logs in.
2. The accounts component confirms the login and calls the cart component's merge interface with the
   account id and the cookie's cart id, before answering the login request.
3. The cart component finds the anonymous cart from the cookie and the account cart from the account id.
4. For each anonymous line, the cart component adds its quantity to the account line of the same variant,
   or adds a new line.
5. The cart component caps each line at the per-variant limit and the cart at 50 units, moving lines that
   do not fit to saved for later.
6. The cart component re-evaluates the coupons of both carts under `specs/rule/coupon-stacking.md`.
7. The cart component marks the anonymous cart `merged`, clears the cookie and resets the account cart's
   TTL, all in one Redis transaction.
8. The storefront shows the merged cart with a notice for every capped line, moved line or dropped coupon.

## Branches

- **[3] The account has no cart** → the anonymous cart becomes the account cart, with its owner set.
- **[3] The anonymous cart is empty or missing** → nothing is merged and the account cart is shown.

## Edge cases

- Logging in twice quickly merges once: the second attempt finds the anonymous cart already `merged`.
- An anonymous line whose variant is no longer available is merged and flagged unavailable.

## Scenarios

### Scenario: Quantities of the same variant are summed

- **GIVEN** an anonymous cart with 2 units of a variant and an account cart with 3 units of it
- **WHEN** @actor:customer logs in
- **THEN** the account cart has one line of 5 units and the anonymous cart is `merged`

### Scenario: Sum capped by the maximum

- **GIVEN** an anonymous cart with 6 units of a variant and an account cart with 7 units of it
- **WHEN** @actor:customer logs in
- **THEN** the line has 10 units and the storefront shows "Quantity reduced to 10, the most you can order"

### Scenario: No account cart yet

- **GIVEN** an anonymous cart with 3 lines and no account cart
- **WHEN** @actor:customer logs in
- **THEN** the same 3 lines are the account cart
