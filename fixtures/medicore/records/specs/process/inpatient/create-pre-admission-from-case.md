title: Create pre-admissions from surgical cases
description: When surgery schedules, reschedules, postpones or cancels an elective case needing admission, inpatient creates, moves or cancels its pre-admission and ICU bed request.
components: inpatient surgery
initiated-by: clock
---
## Purpose

Elective surgery needs a bed. Inpatient follows the OR schedule instead of a second manual booking. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`case-scheduled`, `case-postponed` or `case-cancelled` published by surgery, for an elective case that needs admission.

## Main flow

1. On `case-scheduled`, a pre-admitted stay is created for the case date with specialty and bed type, plus an ICU bed request when the case asks for one. If the case already had a pre-admission (rescheduled), it is moved to the new date.
2. On `case-postponed` or `case-cancelled`, the pre-admission is cancelled and any reserved bed becomes available.

## Edge cases

- The same event delivered twice changes nothing the second time.
- An ambulatory case without admission creates no pre-admission.

## Scenarios

### Scenario: created

- **GIVEN** an elective knee replacement needing admission
- **WHEN** surgery publishes `case-scheduled` for Tuesday
- **THEN** a pre-admitted stay for Tuesday exists

### Scenario: rescheduled

- **GIVEN** a pre-admission for Tuesday
- **WHEN** `case-scheduled` arrives for Thursday
- **THEN** the pre-admission is for Thursday

### Scenario: cancelled

- **GIVEN** a pre-admission with a reserved bed
- **WHEN** `case-cancelled` arrives
- **THEN** the pre-admission is cancelled and the bed is available
