---
title: Delivery outcomes are tracked
description: Bounces, complaints and webhook failures are recorded per message and per endpoint.
status: accepted
serves: [specs/quality/webhook-delivery-delay.md, specs/quality/order-confirmation-delay.md]
body-hash: 65aa47d39ea82b7d46c53a8018bbc82f2e7b9286137b26b862523b56ebdc717a
---

## Context

Sending a message is not delivering it. An email accepted by the provider can bounce, land in spam
or be reported as spam; a webhook can fail for a day before anyone notices. Without per-message
outcomes, @actor:support-agent cannot answer "did my confirmation arrive", and the team cannot see
a deliverability problem until complaints pile up. Mailbox providers start filtering a domain whose
complaint rate goes above 0.3%.

## Decision

Every message and every webhook endpoint carries its delivery outcome, recorded from provider
events and from delivery attempts.

- Each email or SMS log row moves through `queued`, `sent` (the provider accepted it), then
  `delivered`, `bounced` (`hard` or `soft`) or `complained`, with the time of each event and the
  provider's reason text.
- Each webhook delivery records every attempt: time, response status or error, latency, and the
  first 1 KB of the response body.
- Each endpoint keeps a rolling 24-hour success rate, its consecutive failure count and the time of
  its last success, shown to @actor:merchant on the webhooks page.
- Metrics are exported per template key and per endpoint: send-to-delivered delay at p50, p95 and
  p99, bounce rate and complaint rate. They feed `specs/quality/order-confirmation-delay.md` and
  `specs/quality/webhook-delivery-delay.md`.
- Alerts page the on-call engineer when the hard bounce rate exceeds 2% or the complaint rate
  exceeds 0.1% over an hour, or when confirmation p95 exceeds 5 minutes over 15 minutes.

## Alternatives

- **Rely on the email provider's dashboard.** Rejected: it knows nothing about orders or
  endpoints, and @actor:support-agent has no access to it.
- **Record only failures.** Rejected: delays and rates need the successes as well.
- **Track opens and clicks too.** Rejected: tracking pixels collect behaviour we do not use, and
  many mail clients block them anyway.

## Consequences

- Provider callbacks must be received, verified and stored, a small endpoint of its own.
- Outcomes live as long as the notification log, 90 days; aggregates are kept 13 months.
- @actor:support-agent can tell "bounced, wrong address" from "delivered" in one look.
