title: Dose due, overdue and missed applied by the timed-rules job
description: Due, overdue and missed transitions and PRN reminders are applied by the core 1-minute timed-rules job.
serves: specs/process/medication-administration/flag-overdue-and-missed-doses.md specs/process/medication-administration/remind-prn-reassessment.md
depends-on: decisions/hospital-backend/runtime/timed-rules-job.md
---
## Context

Dose states change with time, not with events.

## Decision

MAR applies due, overdue and missed transitions and PRN reassessment reminders in its 1-minute timed-rules job.

## Alternatives

None recorded beyond the core decision.

## Consequences

- Transitions can be up to a minute late, inside the 1-minute notification target.
