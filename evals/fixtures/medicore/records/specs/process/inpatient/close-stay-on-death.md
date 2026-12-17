title: Close the inpatient stay on death
description: When patient-deceased is published for an inpatient, the stay closes as deceased; the bed goes to cleaning once the nurse confirms the body has been removed.
components: hospital-backend staff-web
initiated-by: clock
---
## Purpose

A death on the ward is recorded once, through record-patient-death; the stay and the bed follow. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`patient-deceased` published by patient-registry.

## Main flow

1. If the patient has an admitted or on-leave stay, it becomes deceased; pending requests for them are cancelled.
2. The bed stays occupied until a @actor:nurse confirms the body has been removed; then it becomes dirty and a cleaning request is sent.

## Edge cases

- The same event delivered twice changes nothing the second time.

## Scenarios

### Scenario: death on the ward

- **GIVEN** a patient admitted in 3B-12
- **WHEN** `patient-deceased` is published
- **THEN** the stay is deceased and 3B-12 stays occupied

### Scenario: body removed

- **GIVEN** a deceased stay in 3B-12
- **WHEN** the @actor:nurse confirms the body has been removed
- **THEN** 3B-12 is dirty with a cleaning request

### Scenario: duplicate event

- **GIVEN** a stay already deceased
- **WHEN** the same event is delivered again
- **THEN** nothing changes
