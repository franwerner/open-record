title: Close the ED visit on death
description: When patient-deceased is published for a patient with an open ED visit, the visit closes as deceased.
components: hospital-backend
initiated-by: clock
---
## Purpose

A death in the ED is recorded once, through record-patient-death; the ED visit follows. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`patient-deceased` published by patient-registry.

## Main flow

1. If the patient has an open ED visit that is triaged, in assessment, in observation or awaiting a bed, it becomes deceased, leaves the board, and `ed-visit-closed` is published with outcome deceased.

## Edge cases

- No open ED visit: nothing happens.
- The same event delivered twice changes nothing the second time.

## Scenarios

### Scenario: death in the ED

- **GIVEN** a patient in assessment in the ED
- **WHEN** `patient-deceased` is published for them
- **THEN** the visit is deceased, leaves the board and `ed-visit-closed` is published

### Scenario: no ED visit

- **GIVEN** a patient with no open ED visit
- **WHEN** `patient-deceased` is published
- **THEN** nothing changes in the ED
