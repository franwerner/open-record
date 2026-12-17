title: Escalate unacknowledged results and late preliminary reports
description: Abnormal results unacknowledged after 24 h and normal after 72 h go to the encounter's responsible attending; resident preliminary reports not co-signed in 12 h are flagged to the radiologists.
components: hospital-backend
initiated-by: clock
---
## Purpose

Results and reports must not sit unread. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Each of these, once overdue, is escalated once:

| Item | Due | Escalated to |
|---|---|---|
| Abnormal result or report not acknowledged | 24 hours after release | the encounter's responsible attending @actor:physician |
| Normal result or report not acknowledged | 72 hours after release | the encounter's responsible attending @actor:physician |
| Resident preliminary radiology report not co-signed | 12 hours after signing | the @actor:radiologist reporting worklist |

2. The escalation clears when the item is acknowledged or co-signed.

## Edge cases

- An item already escalated is not escalated again.

## Scenarios

### Scenario: abnormal overdue

- **GIVEN** an abnormal result released 24 hours ago and not acknowledged
- **WHEN** the job runs
- **THEN** it appears for the encounter's responsible attending

### Scenario: normal not yet

- **GIVEN** a normal result released 48 hours ago
- **WHEN** the job runs
- **THEN** nothing is escalated

### Scenario: preliminary report

- **GIVEN** a resident preliminary report signed 12 hours ago and not co-signed
- **WHEN** the job runs
- **THEN** it is flagged on the radiologist worklist
