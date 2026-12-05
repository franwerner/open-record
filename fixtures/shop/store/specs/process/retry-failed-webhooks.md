---
title: Retry failed webhooks
description: Webhook deliveries that failed are retried with backoff, then disabled after too many failures.
status: accepted
components: [notifications]
initiated-by: [scheduler]
body-hash: 429a519c502aeea9303f106a5eb514b0f5406e48656363b92a5141fb4461ac45
---

## Purpose

Webhook deliveries that failed reach @actor:merchant's systems once they recover, and endpoints that
stay down are disabled instead of retried forever.

## Trigger

@actor:scheduler runs the webhook retry job every minute.

## Main flow

1. The job selects `failed` deliveries whose `next_attempt_at` has passed, oldest first, up to
   500 per run.
2. For each, it checks how long ago the first attempt was.
3. A delivery under 24 hours old is set to `sending` and a `deliver-webhook` job is enqueued for it.
4. The attempt follows `specs/process/deliver-webhooks.md`; on failure the next attempt is 1 minute ×
   2^(n-1) later, capped at 4 hours, with ±20% jitter.
5. A delivery 24 hours or more past its first attempt becomes `abandoned`.
6. Its endpoint becomes `disabled`, and every other `queued` or `failed` delivery to it is
   abandoned too.
7. @actor:merchant receives an email naming the endpoint, the last response status and the time of
   the last attempt.

## Edge cases

- A `410 Gone` disables the endpoint on that attempt, without waiting 24 hours.
- More than 500 due deliveries are left for the next run, so the job never exceeds one minute.
- @actor:merchant can resend an abandoned delivery from the delivery log while the log keeps it, 90
  days; the resend puts it back to `queued` and its 24-hour window starts again.

## Scenarios

### Scenario: endpoint recovers within the window

- **GIVEN** a delivery that failed 4 times over 15 minutes
- **WHEN** its next attempt gets `200`
- **THEN** the delivery is `delivered` and the endpoint stays `enabled`

### Scenario: endpoint down for a day is disabled

- **GIVEN** a delivery failing since 24 hours ago
- **WHEN** the retry job runs
- **THEN** the delivery is `abandoned`, the endpoint `disabled`, and @actor:merchant is emailed

### Scenario: gone endpoint disabled at once

- **GIVEN** an endpoint that answers `410`
- **WHEN** a delivery to it is retried
- **THEN** the endpoint is `disabled` without further retries
