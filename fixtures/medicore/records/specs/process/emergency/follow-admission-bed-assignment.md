title: Follow the admission bed assignment
description: When inpatient assigns a bed to an ED admission request, the board shows it; the visit closes as admitted when the patient leaves the ED.
components: emergency inpatient
initiated-by: clock
---
## Purpose

Boarding patients wait for a bed; the ED needs to know when one is assigned and when the patient has left. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`admission-bed-assigned` published by inpatient for the visit's admission request; then `patient-arrived-on-ward` published by inpatient for that patient.

## Main flow

1. On `admission-bed-assigned`, the board shows the assigned ward and bed for the visit.
2. On `patient-arrived-on-ward`, the visit becomes admitted, the box goes to cleaning and `ed-visit-closed` is published with outcome admitted.

## Edge cases

- The same event delivered twice changes nothing the second time.
- A bed reassigned before the patient leaves replaces the one shown.

## Scenarios

### Scenario: bed shown

- **GIVEN** a visit awaiting a bed
- **WHEN** inpatient publishes `admission-bed-assigned` for ward 3B bed 12
- **THEN** the board shows ward 3B bed 12 for the visit

### Scenario: patient leaves

- **GIVEN** a visit with an assigned bed
- **WHEN** the patient leaves the ED for the bed
- **THEN** the visit is admitted and `ed-visit-closed` is published

### Scenario: duplicate event

- **GIVEN** a bed assignment already shown
- **WHEN** the same event is delivered again
- **THEN** nothing changes
