title: Flag long observation
description: A patient in ED observation is flagged at 20 hours; at 24 hours the alert escalates to the charge nurse and the ED physician on duty and repeats every hour until a disposition is recorded.
components: hospital-backend
initiated-by: clock
---
## Purpose

ED observation lasts at most 24 hours. A flag at 20 hours leaves time to decide; past 24 hours the alert escalates, without blocking anything. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Every visit in observation for 20 hours or more is flagged "observation 20 h" on the board, for its responsible @actor:physician and the @actor:ed-charge-nurse.
2. At 24 hours, an alert goes to the @actor:ed-charge-nurse and the ED @actor:physician on duty.
3. The alert repeats every hour until a disposition is recorded. Nothing is blocked.

## Edge cases

- The 20-hour flag is shown once and stays until the visit leaves observation.
- Recording a disposition (discharge, admission request, transfer, left against advice) stops the hourly alert.

## Scenarios

### Scenario: flagged at 20 hours

- **GIVEN** a patient in observation since 20 hours ago
- **WHEN** the job runs
- **THEN** the visit shows "observation 20 h"

### Scenario: not yet

- **GIVEN** a patient in observation since 19 hours 59 minutes ago
- **WHEN** the job runs
- **THEN** no flag is shown

### Scenario: escalation at 24 hours

- **GIVEN** a patient in observation since 24 hours ago
- **WHEN** the job runs
- **THEN** the @actor:ed-charge-nurse and the ED @actor:physician on duty are alerted

### Scenario: hourly repeat

- **GIVEN** a patient in observation since 26 hours ago with no disposition
- **WHEN** the next hour passes
- **THEN** the alert is repeated, the third since 24 hours

### Scenario: disposition stops alert

- **GIVEN** an escalated observation
- **WHEN** the @actor:physician requests admission
- **THEN** no further alert is sent
