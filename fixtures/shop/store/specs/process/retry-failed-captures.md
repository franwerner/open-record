---
title: Retry failed captures
description: Captures that failed for a temporary reason are retried on a schedule before giving up.
status: accepted
components: [payments]
initiated-by: [scheduler]
body-hash: b04ef20463966c31df8da7dda64fd171aba618984cdda44a77c3ada8d99053d6
---

## Purpose

Captures that failed for a temporary reason are tried again three times over 24 hours, so a brief
provider problem does not lose the money for goods already shipped.

## Trigger

@actor:scheduler starts the job every 15 minutes.

## Main flow

1. The job selects captures in `retry_scheduled` whose next attempt time has passed.
2. The job asks @actor:payment-provider for the capture's status when the last outcome was unknown.
3. The job retries the capture, reusing the idempotency key after an unknown outcome or moving to the next attempt's key after a definite failure.
4. The job records the attempt and its outcome as a payment event.
5. On success, the job marks the capture done and publishes `payment.captured`.
6. On another temporary failure, the job schedules the next attempt: 1 hour, 6 hours or 24 hours after the first failure.

## Edge cases

- When step 2 shows the capture already succeeded, steps 3 and 4 are skipped and step 5 follows.
- A permanent failure (expired or voided authorisation, amount refused) stops the retries at once and flags the order.
- After the third failed retry, the payment moves to `capture_failed`, the order is flagged `payment_attention`, and @actor:support-agent gets a task with every attempt and its error.
- Two job runs never take the same capture: rows are claimed with `FOR UPDATE SKIP LOCKED`.

## Scenarios

### Scenario: Retry succeeds

- **GIVEN** a capture that failed with a provider timeout 70 minutes ago
- **WHEN** the job runs
- **THEN** the capture is retried, succeeds, and the payment is `captured`

### Scenario: Retries exhausted

- **GIVEN** a capture whose first three retries failed with provider 503 errors
- **WHEN** the 24-hour attempt also fails
- **THEN** the payment is `capture_failed`, the order is flagged and a task is created for @actor:support-agent

### Scenario: Unknown outcome turns out captured

- **GIVEN** a capture whose last attempt timed out
- **WHEN** the job asks the provider and the capture is there
- **THEN** no new capture is requested and the payment is recorded as `captured`
