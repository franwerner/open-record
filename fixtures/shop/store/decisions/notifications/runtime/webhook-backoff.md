---
title: Webhook retries back off exponentially
description: A failed webhook delivery is retried with exponential backoff for 24 hours, then the endpoint is disabled.
status: accepted
serves: [specs/process/retry-failed-webhooks.md, specs/lifecycle/webhook-delivery.md]
body-hash: 94d26f53f55c819f21c0718fdefde87802fadd8efc96ef4aa4e9f5979b59f74c
---

## Context

Endpoints run by @actor:merchant go down: deploys, expired certificates, firewalls. A delivery that
fails once usually succeeds within minutes, but an endpoint can also stay down for days. Retrying at a fixed
interval hammers an endpoint that is recovering, and retrying forever fills the `webhooks` queue
with deliveries no one will receive. Each delivery attempt has a 10-second timeout.

## Decision

A failed delivery is retried with exponential backoff for 24 hours after its first attempt, then
abandoned, and the endpoint is disabled.

- A failure is a timeout, a connection error, a redirect (redirects are never followed) or any
  status outside 200 to 299.
- The delay before retry `n` is 1 minute × 2^(n-1), capped at 4 hours, with ±20% random jitter:
  1, 2, 4, 8, 16, 32, 64 and 128 minutes, then every 4 hours. That makes at most 13 attempts, the
  last about 20 hours after the first.
- The retry time is stored on the delivery as `next_attempt_at`; `specs/process/retry-failed-webhooks.md`
  picks due deliveries every minute.
- When a delivery is still failing 24 hours after its first attempt, it becomes `abandoned`, its
  endpoint becomes `disabled`, and every other queued delivery for that endpoint is abandoned too.
- @actor:merchant receives an email naming the endpoint, the last status code and the time of the
  last attempt. Re-enabling the endpoint sends new events only; @actor:merchant can resend an
  abandoned or delivered delivery from the delivery log for as long as the log keeps it (90 days),
  which queues it again with a fresh 24-hour window.
- A `410 Gone` response disables the endpoint at once, without further retries.

## Alternatives

- **Fixed interval, every 5 minutes for 24 hours.** Rejected: 288 attempts per delivery, most of
  them against an endpoint that is still down.
- **Retry forever, never disable.** Rejected: the queue grows without bound and a forgotten
  endpoint keeps costing workers.
- **Disable after a fixed number of consecutive failures, such as 10.** Rejected: on a busy store
  10 failures arrive within a minute, so a 5-minute deploy would disable the endpoint.

## Consequences

- A receiver that is down for under 24 hours gets every event, late and possibly out of order;
  receivers must order events by their `occurred_at` field, not by arrival.
- A receiver down for longer loses events until @actor:merchant re-enables it and resends.
- Deliveries are at least once: a receiver that answered too slowly may see the same event twice
  and must deduplicate on the event id.
