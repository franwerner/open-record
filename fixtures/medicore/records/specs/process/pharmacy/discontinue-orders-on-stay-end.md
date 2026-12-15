title: Discontinue orders when the stay ends
description: When an inpatient stay is discharged, transferred out or the patient dies, every active or held inpatient medication order is discontinued.
components: hospital-backend
initiated-by: clock
---
## Purpose

Inpatient orders must not outlive the stay. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`patient-discharged` or `stay-transferred-out` published by inpatient, or `patient-deceased` published by patient-registry.

## Main flow

1. Every active, emergency-active, pending or on-hold inpatient medication order of the stay is discontinued with the reason (discharge, transfer, death).
2. Doses still in carts are listed for return.

## Edge cases

- The same event delivered twice changes nothing the second time.
- Take-home prescriptions are not affected.

## Scenarios

### Scenario: discharge

- **GIVEN** 5 active orders
- **WHEN** the patient is discharged
- **THEN** all 5 are discontinued with reason discharge

### Scenario: duplicate event

- **GIVEN** orders already discontinued
- **WHEN** the event arrives again
- **THEN** nothing changes
