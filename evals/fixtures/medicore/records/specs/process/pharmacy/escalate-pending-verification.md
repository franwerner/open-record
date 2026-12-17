title: Escalate pending verification
description: Unverified orders escalate to the pharmacist on duty at 30 min (STAT) or 2 h (routine), then to the head of pharmacy at 4 h; emergency-active orders not verified within 60 min escalate too.
components: hospital-backend
initiated-by: clock
---
## Purpose

Verification must not become the bottleneck of treatment. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Each overdue item is escalated once:

| Item | Due | Escalated to |
|---|---|---|
| STAT order pending verification | 30 minutes | the @actor:pharmacist on duty |
| Routine order pending verification | 2 hours | the @actor:pharmacist on duty |
| Any order pending verification | 4 hours | the head of pharmacy |
| Emergency-active order not verified | 60 minutes after the first dose | the @actor:pharmacist on duty |

2. The escalation clears when the order is verified or rejected.

## Scenarios

### Scenario: STAT 30 minutes

- **GIVEN** a STAT order pending for 30 minutes
- **WHEN** the job runs
- **THEN** the @actor:pharmacist on duty is alerted

### Scenario: head of pharmacy

- **GIVEN** a routine order pending for 4 hours
- **WHEN** the job runs
- **THEN** the head of pharmacy is alerted

### Scenario: emergency first dose

- **GIVEN** an emergency-active order whose first dose was 60 minutes ago
- **WHEN** the job runs
- **THEN** the @actor:pharmacist on duty is alerted
