title: Close the account after the episode ends
description: 48 hours after discharge or ED visit close, the account stops capturing charges and goes under review.
components: hospital-backend
initiated-by: clock
---
## Purpose

Late charges (results, doses documented late) arrive after discharge; 48 hours lets them land before review. Recorded as initiated by @actor:clock: the episode end is an internal event, the grace period is timed.

## Trigger

`patient-discharged`, `stay-transferred-out`, `ed-visit-closed` or `encounter-closed` (outpatient); then every minute for the grace period.

## Main flow

1. The episode end is recorded on the account.
2. 48 hours later, the account becomes under review and stops capturing charges.

## Scenarios

### Scenario: grace period

- **GIVEN** a stay discharged 47 hours ago
- **WHEN** a result is released for it
- **THEN** the charge lands on the account

### Scenario: closed

- **GIVEN** a stay discharged 48 hours ago
- **WHEN** the time passes
- **THEN** the account is under review
