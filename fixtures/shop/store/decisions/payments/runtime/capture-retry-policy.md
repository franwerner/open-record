---
title: Failed captures are retried three times
description: A capture that fails for a temporary reason is retried three times over 24 hours, then the order is flagged.
status: accepted
serves: [specs/process/retry-failed-captures.md]
depends-on: [decisions/payments/runtime/idempotency-keys-to-provider.md]
body-hash: 6e16c1252ab070980d39e7f0eda5e017bbebd6e4158b9ed15e98d8d309217515
---

## Context

Capture runs when a shipment is handed to @actor:carrier, days after the authorisation. About 0.4% of
captures fail, and most of those for temporary reasons: a provider timeout, a 5xx, an issuer that is
briefly unreachable, a rate limit. The goods are already on their way, so giving up at the first failure
loses money, and retrying forever hides the rare permanent failure (an expired or cancelled
authorisation) that needs a person.

## Decision

A capture that fails for a temporary reason is retried three times over 24 hours, then the order is
flagged.

- Temporary: a timeout, a connection error, a provider 5xx or 429, or an issuer answer the provider marks
  as retryable. Permanent: the authorisation expired, was voided, or the provider refuses the amount.
- Retries are 1 hour, 6 hours and 24 hours after the first failure, run by `specs/process/retry-failed-captures.md`.
- Every retry of an outcome that was unknown reuses the capture's idempotency key; after a definite
  temporary failure the attempt number and key move on
  (`decisions/payments/runtime/idempotency-keys-to-provider.md`).
- A permanent failure is not retried. When the authorisation expired, payments tries one new
  authorisation for the amount, with the saved token if there is one; if that fails too, the order is
  flagged at once.
- After the third failed retry, the payment moves to `capture_failed`, the order is flagged
  `payment_attention`, and @actor:support-agent gets a task with the attempts and their errors.
- Shipping is never stopped or recalled because of a failed capture.

## Alternatives

- **No retries; flag at the first failure.** Rejected: most failures clear within hours, and support
  would handle hundreds of cases a month.
- **Retry every 15 minutes until it works.** Rejected: hammers a struggling provider and hides
  permanent failures.
- **Hold shipping until capture succeeds.** Rejected: delays parcels for a 0.4% failure rate.

## Consequences

- Most temporary failures clear without anyone noticing.
- Up to 24 hours pass between shipping and knowing that a capture will not succeed.
- Some goods ship and are never paid for; the flagged orders are the list to chase.
