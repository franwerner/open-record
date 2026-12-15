title: Surgery publishes case events; checks consent synchronously
description: Scheduling a case publishes case-scheduled, from which inpatient creates the pre-admission; readiness checks query the consent module's published interface synchronously.
serves: specs/flow/surgery/schedule-surgical-case.md specs/rule/surgery/case-readiness.md
depends-on: decisions/hospital-backend/structure/modulith-events-and-kafka.md
---
## Context

Surgery needs inpatient to prepare a bed, and needs to know whether consent exists.

## Decision

- Scheduling, moving and cancelling a case publish events (`case-scheduled` and its counterparts); inpatient creates, moves or cancels the pre-admission from them.
- Readiness checks ask the consent module's published interface synchronously whether a valid consent exists for the procedure.

## Alternatives

- **Surgery calls inpatient directly.** Not chosen: it follows the events decision.

## Consequences

- A pre-admission appears a moment after scheduling.
- Verification: import rules so surgery uses only consent's published interface.
