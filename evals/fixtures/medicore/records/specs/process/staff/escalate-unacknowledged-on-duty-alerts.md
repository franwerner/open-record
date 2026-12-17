title: Escalate unacknowledged on-duty alerts
description: A clinical alert to the person on duty or on call not acknowledged within 10 minutes escalates to the chief of service, then the medical director.
components: hospital-backend nurse-mobile
initiated-by: clock
---
## Purpose

An alert nobody acknowledges is an alert nobody received. Triggered by @actor:clock.

## Trigger

Every minute, for clinical alerts routed to a role on duty.

## Main flow

1. An alert with no escalation of its own in its domain, not acknowledged 10 minutes after delivery, goes to the chief of service (a role).
2. Not acknowledged 10 minutes after that, it goes to the medical director (a role).
3. Acknowledgement by anyone in the chain stops it.
4. Alerts whose domain defines its own escalation (critical results, pharmacy verification, ED observation and others) are left to that escalation.

## Scenarios

### Scenario: escalated

- **GIVEN** a critical result alert to the on-call physician, unacknowledged for 10 minutes
- **WHEN** the job runs
- **THEN** the chief of service is alerted

### Scenario: stopped

- **GIVEN** an escalated alert
- **WHEN** the chief of service acknowledges it
- **THEN** it does not reach the medical director
