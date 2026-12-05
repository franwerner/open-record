---
title: Payment webhooks are verified and deduplicated
description: A provider webhook is accepted only with a valid signature and is applied once per event id.
status: accepted
serves: [specs/process/handle-payment-webhook.md]
body-hash: 750ecfda1220642ba7e018904d0cea4f28a9d817f0d4db2c13cf89927b635c13
---

## Context

@actor:payment-provider reports authorisations, captures, refunds and disputes by posting webhooks to a
public URL. Anyone can post to that URL, and the provider itself delivers at least once: it retries any
delivery not answered with a 2xx within 10 seconds, for up to 3 days, and occasionally sends the same
event twice even when answered. Applying a forged or duplicated `refund.succeeded` would mark money as
returned that was not, or count it twice.

## Decision

A provider webhook is accepted only with a valid signature and is applied once per event id.

- The provider signs `<timestamp>.<raw body>` with HMAC-SHA256 under a per-endpoint secret kept in the
  vault. The handler recomputes it over the raw bytes, before parsing, and compares in constant time.
- A missing or wrong signature answers 400 and is counted; the body is not stored.
- A timestamp more than 5 minutes away from our clock answers 400, so a captured request cannot be
  replayed later.
- The event id is inserted into `processed_provider_events` with a unique constraint in the same
  transaction that stores the raw event. A duplicate answers 200 and does nothing else.
- Processed ids are kept for 30 days, ten times the provider's retry period.
- The handler answers 200 within 2 seconds and leaves the work to a job (`specs/process/handle-payment-webhook.md`).
- During a secret rotation, both the old and the new secret are accepted for 24 hours.

## Alternatives

- **Trust the source IP range.** Rejected: provider ranges change, and proxies hide the source.
- **Fetch every event back from the provider's API instead of verifying.** Rejected: one extra call per
  event, and still no deduplication.
- **Deduplicate by payment and event type.** Rejected: two partial refunds of the same payment are two
  distinct events of the same type.

## Consequences

- Forged and replayed webhooks are refused before any state changes.
- A clock drift above 5 minutes on our servers refuses genuine webhooks; NTP drift is monitored.
- The processed-events table grows with traffic and is purged daily.
