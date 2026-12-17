title: Discharge an inpatient
description: A physician or resident signs the discharge order (a resident's needs the attending's co-signature), the nurse confirms the patient has left, and the bed goes to housekeeping; the discharge summary must be signed within 24 hours.
components: hospital-backend staff-web nurse-mobile
initiated-by: physician resident-physician nurse
---
## Purpose

Discharge ends the stay. The order comes from a @actor:physician or @actor:resident-physician; the stay ends when the @actor:nurse sees the patient leave.

## Main flow

1. The @actor:physician signs the discharge order, with the discharge destination.
2. When the patient leaves the ward, the @actor:nurse confirms departure: the stay becomes discharged, the bed becomes dirty, a cleaning request is sent and `patient-discharged` is published.
3. The discharge summary is signed within 24 hours of the discharge order.

## Branches

- **[1] a @actor:resident-physician signs the discharge order**: it takes effect only once the attending @actor:physician has co-signed it; until then the @actor:nurse cannot confirm departure.

## Edge cases

- The discharge order can be signed before the discharge summary.
- A discharge summary not signed 24 hours after the discharge order is flagged to the responsible @actor:physician.

## Errors facing the actor

- Confirming departure without a discharge order in effect: "No discharge order is in effect". Nothing changes.

## Scenarios

### Scenario: discharged

- **GIVEN** an admitted patient in 3B-12 with a signed discharge order
- **WHEN** the @actor:nurse confirms they have left
- **THEN** the stay is discharged, 3B-12 is dirty with a cleaning request and `patient-discharged` is published

### Scenario: resident order awaiting co-signature

- **GIVEN** a discharge order signed by a @actor:resident-physician and not yet co-signed
- **WHEN** the @actor:nurse tries to confirm departure
- **THEN** the message "No discharge order is in effect" is shown

### Scenario: resident order co-signed

- **GIVEN** a resident's discharge order co-signed by the attending
- **WHEN** the @actor:nurse confirms departure
- **THEN** the stay is discharged

### Scenario: summary overdue

- **GIVEN** a discharge order signed 24 hours ago and no signed summary
- **WHEN** the time passes
- **THEN** the missing summary is flagged to the responsible @actor:physician

### Scenario: no order

- **GIVEN** an admitted patient without a discharge order
- **WHEN** the @actor:nurse tries to confirm departure
- **THEN** the message "No discharge order is in effect" is shown
