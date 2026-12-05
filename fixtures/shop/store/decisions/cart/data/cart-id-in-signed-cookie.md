---
title: The cart is found by a signed cookie
description: "A guest's cart id travels in a signed, HTTP-only cookie."
status: accepted
body-hash: 2adcc18340b19f37d83522ad5a8bb596b145edb7dfc6efeb0bb62baacdd5e09c
---

## Context

@actor:guest has no account and no session record, yet must find the same cart on every request for up
to 30 days. A cart id taken from a plain cookie or a URL parameter could be guessed or swapped, letting
one shopper read or change another's cart, including the email address entered at checkout. Script
access to the id would let any injected script on the storefront read it.

## Decision

The cart id of @actor:guest travels in a signed, HTTP-only cookie.

- The cart id is a random 128-bit value (UUID version 4), never a sequence.
- The cookie `sf_cart` holds `<cart_id>.<signature>`, where the signature is HMAC-SHA256 of the cart id
  with a server key read from the vault.
- It is set with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age` of 30 days, refreshed on
  each cart write so it lives as long as the cart.
- A cookie with a missing or wrong signature is ignored and cleared; the request proceeds as if there
  were no cart, and the event is counted, not logged with the value.
- The signing key is rotated every 90 days; the previous key is accepted for 30 days after rotation,
  then cookies signed with it are ignored.
- When @actor:customer is logged in, the cart is found by the account id
  (`decisions/cart/data/carts-in-redis.md`) and the cookie is only used once, to merge the anonymous
  cart on login.

## Alternatives

- **Plain cookie with the cart id.** Rejected: random ids are hard to guess, but a signature also makes
  tampering detectable and lets us revoke all cookies by rotating the key.
- **Cart id in local storage, sent by script.** Rejected: readable by any script on the page.
- **A full anonymous session.** Rejected: a server-side session for every visitor, most of whom never
  add anything.

## Consequences

- A cart cannot be reached without its cookie; sharing a cart between browsers is not possible for
  guests.
- Rotating the key after the 30-day overlap drops the carts of guests who return later than that,
  which is accepted.
- Clearing cookies loses the cart of @actor:guest; logging in is the way to keep a cart across devices.
