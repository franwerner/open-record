---
title: One abandoned-cart reminder at most
description: An abandoned cart triggers a single reminder email, never a series, and only with marketing consent.
status: accepted
serves: [specs/process/remind-abandoned-cart.md]
body-hash: 82d388ff19184fc970dac28e58f0cd878cc835aea15d7102c3538315557fa983
---

## Context

Reminding a shopper of a forgotten cart recovers some sales, but every extra email raises unsubscribe and
spam complaint rates, which hurt the deliverability of order confirmations sent from the same domain. A
trial of three reminders (after 1 hour, 1 day and 3 days) recovered barely more than one reminder and
tripled unsubscribes. A reminder is also marketing, so it needs the shopper's consent.

## Decision

An abandoned cart triggers a single reminder email, never a series, and only with marketing consent.

- A cart is eligible once it has at least one available line, belongs to @actor:customer with a verified
  email, and has not been changed for 24 hours.
- @actor:customer must have opted in to marketing email
  (`specs/flow/manage-notification-preferences.md`); without consent no reminder is sent, whatever
  else holds.
- The reminder is sent at most once per cart: the cart's `reminded_at` is set in the same Redis
  transaction that enqueues the email, and a cart with `reminded_at` set is never eligible again, even
  after new changes.
- At most one reminder is sent per account in 7 days, across all their carts.
- No reminder is sent for carts of @actor:guest, since there is no consented address for them.
- The email lists up to three items with their current prices and links back to the cart; it offers no
  discount.

## Alternatives

- **A series of two or three reminders.** Rejected: marginal recovery, three times the unsubscribes.
- **A reminder with a discount code.** Rejected: teaches shoppers to abandon carts to get one.
- **Reminders without explicit consent as "transactional".** Rejected: a reminder is marketing under
  `decisions/notifications/domain-logic/transactional-ignores-preferences.md`.

## Consequences

- Some sales that a second reminder would have recovered are lost, deliberately.
- The `reminded_at` flag lives with the cart and disappears with it after 30 days.
- The effect is measured through `decisions/cart/observability/abandoned-cart-metrics.md`.
