title: Registry call: 10 s timeout, no retry, Resilience4j circuit breaker
description: The registration-time registry check times out at 10 s, is not retried, and sits behind a Resilience4j circuit breaker that opens after 5 failures in 30 s.
serves: specs/flow/patient-registry/register-patient.md
depends-on: decisions/hospital-backend/integration/patient-registry/national-registry-via-integration.md
---
## Context

A @actor:receptionist is waiting at the desk while the RUT is checked. When the registry is down, register-patient already falls back to registering the patient as unverified.

## Decision

- Timeout: 10 seconds.
- No synchronous retry; the unverified path and the 15-minute verification job are the retry.
- A Resilience4j circuit breaker opens after 5 failures within 30 seconds and goes half-open after 60 seconds. While open, registration goes straight to the unverified path without waiting.

## Alternatives

- **Retrying at the desk.** Rejected: it makes the @actor:receptionist wait longer for an answer the background job will get anyway.

## Consequences

- During a registry outage registrations stay fast.
- Verification: injected failures, pre-release.
