---
title: Every provider call carries an idempotency key
description: Each call to the payment provider sends an idempotency key derived from the operation, so retries never double charge.
status: accepted
serves: [specs/process/capture-authorized-payments.md, specs/process/retry-failed-captures.md]
body-hash: bcb4abf836060eb7b0cc1aa85f0e4113014a39d7ad2a3983c46264b8bfe2b840
---

## Context

Calls to @actor:payment-provider time out, and a timeout says nothing about whether the provider acted.
Capture runs from a job that may be retried after a crash, and capture failures are retried on a
schedule (`decisions/payments/runtime/capture-retry-policy.md`). Without protection, one retried capture
in testing charged a card twice, and a refund resubmitted after a deploy refunded twice. The provider
accepts an `Idempotency-Key` header on every write and returns the first result for a repeated key for
at least 24 hours.

## Decision

Each write call to the provider sends an idempotency key derived from the operation, never a random one.

- The key is `<operation>:<shopfront id>:<attempt>`: for example `authorise:pay_8812:1`,
  `capture:cap_4410:1`, `refund:ref_207:1`. The ids are created and stored before the call is made.
- A call whose outcome is unknown (timeout, connection reset, 5xx) is repeated with the same key, so
  the provider returns the first result instead of acting twice.
- The attempt number grows only after a definite failure, one the provider answered with a decline or
  a 4xx error; that is a new attempt and gets a new key.
- Before retrying with a key older than 20 hours, payments first calls `getStatus` for the operation,
  because the provider may have forgotten the key.
- Keys are stored on the payment event that records the call, so a retry after a restart rebuilds the
  same key.

## Alternatives

- **Random keys per call.** Rejected: a retry after a crash would not know the first key.
- **Query status before every retry instead of keys.** Rejected: a second round trip per retry, and
  still a race between the query and the write.
- **No retries of provider writes.** Rejected: every timeout would become a support case.

## Consequences

- Retrying a provider call is always safe within the provider's key window.
- Every operation needs its Shopfront id before the call, which ties the call to a stored row.
- Retries after 20 hours depend on the status query being correct.
