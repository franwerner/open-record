title: Open encounters automatically
description: An encounter opens automatically for each ED visit, each inpatient stay and each outpatient check-in; the inpatient encounter closes with the discharge.
components: hospital-backend
initiated-by: clock
---
## Purpose

Clinicians document without opening encounters by hand for the usual contacts. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`ed-visit-arrived` published by emergency, `stay-admitted` published by inpatient, `appointment-checked-in` published by scheduling; and `patient-discharged`, `stay-transferred-out` or `patient-deceased` for an inpatient stay.

## Main flow

1. On each arrival, admission or check-in, one encounter of the matching type opens for it and `encounter-opened` is published.
2. When an inpatient stay ends, its encounter closes and `encounter-closed` is published.

## Edge cases

- The same event delivered twice opens one encounter.
- ED and outpatient encounters are not closed automatically; they close through close-encounter.

## Scenarios

### Scenario: ED visit

- **GIVEN** a patient arriving at the ED
- **WHEN** the ED visit is registered
- **THEN** one ED encounter is open for it

### Scenario: stay discharged

- **GIVEN** an inpatient encounter
- **WHEN** the stay is discharged
- **THEN** the encounter is closed and `encounter-closed` is published

### Scenario: duplicate event

- **GIVEN** an outpatient check-in already processed
- **WHEN** the event is delivered again
- **THEN** no second encounter is opened
