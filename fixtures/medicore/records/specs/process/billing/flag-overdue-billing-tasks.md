title: Flag overdue billing tasks
description: GRD coding is flagged to the him-officer at day 5 after discharge (due day 7); pending bonos are flagged to the billing manager at 72 hours.
components: hospital-backend
initiated-by: clock
---
## Purpose

Billing deadlines are tracked by the system. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

| Item | Flagged | To |
|---|---|---|
| Stay under a GRD agreement not yet coded | 5 days after discharge (due at 7) | the @actor:him-officer |
| Pending bono not regularised | 72 hours after check-in | the billing manager |

Each item is flagged once; the flag clears when it is done.

## Scenarios

### Scenario: GRD day 5

- **GIVEN** a stay discharged 5 days ago and not coded
- **WHEN** the job runs
- **THEN** the @actor:him-officer is flagged

### Scenario: bono 72 hours

- **GIVEN** a pending bono from 72 hours ago
- **WHEN** the job runs
- **THEN** the billing manager is flagged
