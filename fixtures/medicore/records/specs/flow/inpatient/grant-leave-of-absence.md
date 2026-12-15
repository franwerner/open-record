title: Grant a leave of absence
description: A physician authorises leave for up to 48 hours; the bed is held and the stay is on leave.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Some patients may spend a short time at home without being discharged. Their bed waits for them. A @actor:physician or @actor:resident-physician authorises it.

## Main flow

1. The @actor:physician authorises leave with the expected return time, at most 48 hours from departure.
2. When the patient leaves, the stay becomes on-leave and the bed is held.

## Edge cases

- A patient still on leave 48 hours after departure is flagged to the ward's head nurse.

## Errors facing the actor

- Expected return more than 48 hours away: "Leave can last at most 48 hours". Nothing is granted.

## Scenarios

### Scenario: leave granted

- **GIVEN** an admitted patient
- **WHEN** the @actor:physician grants leave returning in 24 hours and the patient leaves
- **THEN** the stay is on-leave and the bed is held

### Scenario: too long

- **GIVEN** an admitted patient
- **WHEN** the @actor:physician grants leave returning in 49 hours
- **THEN** the message "Leave can last at most 48 hours" is shown

### Scenario: overdue return

- **GIVEN** a patient on leave since 48 hours ago
- **WHEN** the time passes
- **THEN** they are flagged on the bed board
