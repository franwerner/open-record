---
title: Guest orders are tied to an email
description: A guest order is reachable only through a signed link sent to its email, and is attached to an account later created with that email.
status: accepted
serves: [specs/flow/checkout-as-guest.md]
body-hash: a2c824a9e64820e835033be1be9b576554ba92406c9a52bdca8c1c03cf42c7c1
---

## Context

@actor:guest places orders without an account and still needs to see the order, its tracking and its
return options afterwards. An order lookup by order number and email would let anyone who knows both
see a name, an address and items bought; order numbers are short and sequential
(`decisions/orders/contracts/human-readable-order-numbers.md`), so guessing them is cheap.

## Decision

An order placed without an account is reachable only through a signed link sent to the email given at
checkout.

- The link carries the order id and an expiry, signed with HMAC-SHA256 under a key from the vault
  (`decisions/platform/security/secrets-in-a-vault.md`). It is valid for 90 days, long enough to cover
  delivery and the 30-day return window.
- The link is in the order confirmation and every later email about the order. From the order page,
  "email me my link" sends a fresh one to the address on the order, never to an address typed there.
- The link grants read access to that one order plus the actions the order allows: cancel before
  picking, request a return. It never shows the full card number or other orders.
- There is no lookup form by order number and email.
- When an account is created with that email and the email is verified, every order placed with it
  without an account is attached to the account, and the links keep working until they expire.

## Alternatives

- **Lookup by order number and email.** Rejected: both are easy to guess or obtain.
- **Create an account automatically at checkout.** Rejected: the person did not choose an account, and
  an account without a password needs a link anyway.
- **Links that never expire.** Rejected: emails get forwarded and leak; 90 days covers the order's
  useful life.

## Consequences

- Access to an order without an account depends on access to the mailbox.
- A lost email means asking for a new link; @actor:support-agent can resend it, but only to the address
  on the order.
- Attaching orders on email verification needs the accounts component to publish `account.email_verified`.
