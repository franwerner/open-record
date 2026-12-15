title: Timed rules run in a 1-minute ShedLock job
description: Behaviour due at a point in time (expiries, flags, escalations) is applied by a ShedLock-guarded job running every minute in the owning module, not by delayed messages.
depends-on: decisions/hospital-backend/runtime/scheduled-jobs-shedlock.md
---
## Context

Several modules have behaviour due at a time rather than on an event: waitlist offer expiry and no-shows in scheduling, re-triage, long-wait and observation flags in emergency. First settled for scheduling, then promoted to apply to all modules.

## Decision

Each module that has timed rules runs a `@Scheduled` job guarded by ShedLock every minute, which applies every rule that has fallen due.

## Alternatives

- **Delayed messages.** Rejected: Kafka has no native delay, and the team does not want another broker.

## Consequences

- Timed behaviour happens up to one minute late; specs and quality targets must allow for that.
- Verification: an integration test of a failed run followed by a successful one.
