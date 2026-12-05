---
title: Transactional messages ignore preferences
description: Order, payment and security messages are always sent; preferences only govern marketing.
status: accepted
serves: [specs/flow/manage-notification-preferences.md]
body-hash: 539a2affb5af8e55e37755099cafe1c5527f52a0e0825473169f0232d21c810c
---

## Context

@actor:customer can turn off marketing email and SMS (`specs/flow/manage-notification-preferences.md`).
Some messages, though, are part of the contract of buying: proof that an order was placed, word that
it shipped, a password reset someone asked for, a warning that an account was locked. If a
preference could silence those, @actor:customer would lose the receipt they need for a return, and
an account takeover would go unnoticed. Consumer law in several of the countries served also
requires an order confirmation on a durable medium.

## Decision

Messages are classed as `transactional` or `marketing` by their template key, and preferences only
govern `marketing`.

- Transactional: order confirmation, cancellation, payment failure, refund, shipping notification,
  return updates, password reset, email verification, account locked, account deletion. These are
  always emailed to the address on the order or account.
- Marketing: newsletters, product announcements, abandoned-cart reminders and back-in-stock offers.
  They need an explicit opt-in, default off, and every one carries a one-click unsubscribe link.
- SMS is a channel choice, not a message class: it carries shipping updates only, and only when
  opted in (`decisions/notifications/integration/sms-is-optional.md`). Turning SMS off never stops
  the shipping email.
- A template key's class is fixed in code; @actor:merchant cannot reclassify a template from the
  back office.
- An address on the suppression list after a hard bounce receives nothing, of either class; that
  is a delivery limit, not a preference.

## Alternatives

- **Every message honours preferences.** Rejected: an opted-out @actor:customer would get no order
  confirmation and no security warnings.
- **Ask for transactional consent separately.** Rejected: transactional mail needs no consent, and
  an extra checkbox at checkout lowers conversion.
- **Let @actor:merchant classify each template.** Rejected: one misclassified marketing template
  would ignore opt-outs and breach consent law.

## Consequences

- Marketing content must never be added to a transactional template; reviews of template drafts
  check for it.
- @actor:customer cannot fully stop email while they have orders in progress, which the
  preferences page says plainly.
