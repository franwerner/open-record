title: Check-in calls billing synchronously with a 10 s timeout
description: Check-in calls billing's published module interface synchronously; after 10 seconds without an answer the receptionist is offered payment pending.
serves: specs/flow/scheduling/check-in-patient.md
depends-on: decisions/hospital-backend/structure/modular-monolith.md
---
## Context

Check-in waits for billing to settle the copayment or bono, with a patient standing at the desk.

## Decision

Check-in calls billing's published module interface synchronously, in-process. After 10 seconds without an answer the @actor:receptionist is offered to check in with "payment pending".

## Alternatives

None recorded.

## Consequences

- A slow billing module costs the desk at most 10 seconds per patient.
- Verification: injected billing delays, pre-release.
