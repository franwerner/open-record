title: Timed expiries run in a 1-minute ShedLock job
description: Waitlist offer expiry, no-show marking and the midnight in-progress flag run in a scheduled job every minute, not as delayed messages.
serves: specs/process/scheduling/offer-freed-slot-to-waitlist.md specs/process/scheduling/mark-no-shows.md specs/process/scheduling/complete-appointment-on-encounter-closed.md
depends-on: decisions/hospital-backend/runtime/timed-rules-job.md
---
## Context

Several scheduling behaviours happen at a time rather than on an event: an offer expiring after 2 hours, an appointment becoming no-show 30 minutes after its start, the midnight flag.

## Decision

Scheduling applies its timed rules (waitlist offer expiry, no-show marking, the midnight in-progress flag) in the 1-minute job the core timed-rules decision prescribes.

## Alternatives

- **Delayed messages.** Rejected: Kafka has no native delay, and the team does not want another broker.

## Consequences

- Expiries happen up to one minute late.
- Verification: an integration test of a failed run followed by a successful one.
