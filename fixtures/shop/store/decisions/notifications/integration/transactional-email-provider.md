---
title: One transactional email provider
description: Emails are sent through one transactional email provider, behind a port.
status: accepted
serves: [specs/process/send-order-confirmation.md, specs/process/send-shipping-notification.md]
depends-on: [decisions/platform/structure/ports-and-adapters.md]
body-hash: d39d00d5e5615cea38b9e7edf822d5faf2d606f57963eeb7e378aeb0ee395373
---

## Context

Shopfront sends about 4,000 transactional emails on an ordinary day and up to 25,000 on a sale day:
order confirmations, shipping notifications, password resets, account locks and the daily report.
Running our own mail servers means managing IP reputation, SPF, DKIM and DMARC alignment, bounce
parsing and feedback loops with mailbox providers, which no one on the team does well. Deliverability
is the real requirement: a confirmation in the spam folder becomes a support ticket for
@actor:support-agent within the hour.

## Decision

Every email leaves through one external transactional email provider, reached through the
`EmailSender` port that the notifications component owns, as
`decisions/platform/structure/ports-and-adapters.md` requires.

- The port takes a rendered message (recipient, subject, HTML and text parts, template key and
  version, message id) and returns the provider's message id or a typed failure: `rejected`
  (permanent, never retried) or `unavailable` (temporary, retried by the job queue).
- Only the adapter knows the provider's API, credentials and payload format. Credentials come from
  the vault at start-up (`decisions/platform/security/secrets-in-a-vault.md`).
- The provider signs with our domain's DKIM key and sends from `orders@` and `no-reply@` on
  Shopfront's sending subdomain, so marketing mail sent elsewhere cannot hurt its reputation.
- The provider reports `delivered`, `bounced` and `complained` events back to a signed callback
  endpoint; the adapter turns them into delivery records (see
  `decisions/notifications/observability/delivery-tracking.md`).
- A hard bounce or a complaint adds the address to a suppression list kept by the notifications
  component; suppressed addresses receive no further email until @actor:support-agent clears them.

## Alternatives

- **Own SMTP servers.** Rejected: deliverability work is a specialism, and a new IP range needs
  weeks of warm-up before mailbox providers trust it.
- **Two providers with automatic failover.** Rejected for now: double the DNS records, templates
  tested twice, and the provider's 99.95% monthly availability already meets our needs. The port
  keeps a second adapter possible.
- **Calling the provider's SDK directly from each component.** Rejected: every component would
  carry provider knowledge, and changing provider would touch the whole platform.

## Consequences

- An outage at the provider delays every email; jobs wait and retry, nothing is lost.
- Per-message cost (about 0.1 cents) grows with volume; it stays below 1% of hosting costs.
- Tests use an in-memory adapter that records messages, so no test sends real email.
- Changing provider is one new adapter plus DNS changes, not a platform-wide change.
