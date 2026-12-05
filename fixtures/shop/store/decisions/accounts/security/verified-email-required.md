---
title: A verified email is required to buy
description: An account must verify its email before it can place an order.
status: accepted
serves: [specs/flow/sign-up.md]
body-hash: 1d701b0053ef063739084c990f27f8212a1929478f5d780e43b4e9aa94aa5fb2
---

## Context

An order's confirmation, shipping updates, return labels and refund notices all go to the account's
email. Before this decision, about 3% of new accounts had a mistyped email: their orders shipped, but
the @actor:customer never received a confirmation and opened a support ticket or a chargeback. Accounts
created with someone else's email also received the orders that person placed as a @actor:guest.

## Decision

An account must **verify its email before it can place an order**:

- Sign-up sends a verification link. The token is 32 random bytes, stored as a SHA-256 hash, valid for
  48 hours and once. A new link can be requested at most 3 times per hour; each new one invalidates the
  previous.
- An unverified account can log in, browse, fill a cart and save addresses. Starting checkout or placing
  an order answers the checkout error code `email_unverified`
  (checkout/contracts/checkout-error-codes), and the storefront offers to resend the link.
- Completing a password reset through the emailed link also verifies the email, because it proves the
  same thing.
- Orders placed as a @actor:guest with that email are attached to the account only once it is verified.
- Changing the email of a verified account keeps the old address until the new one is verified.
- A @actor:guest who does not want an account can still check out without one.

## Alternatives

- **No verification.** Rejected: the mistyped-email support tickets and the misattached orders
  are the reason for this decision.
- **Verify after the first order.** Rejected: the first order is where a wrong address does the damage.
- **Verify with a 6-digit code instead of a link.** Rejected for sign-up: a link works from the email
  in one tap; a code needs the two screens side by side. It can be revisited for the mobile app.

## Consequences

- One more step before the first purchase; checkout as a @actor:guest remains for those who will not take it.
- Confirmation and shipping emails reach the right person.
- Unverified accounts accumulate; they hold no orders and are kept until deleted.
