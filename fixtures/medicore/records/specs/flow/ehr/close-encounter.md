title: Close an encounter
description: A physician closes an outpatient, ED or ad hoc encounter once it has a signed note and a principal ICD-10 diagnosis; inpatient encounters close with the discharge.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Closing an encounter says its documentation is complete; scheduling and billing follow it.

## Main flow

1. The @actor:physician or @actor:resident-physician closes an outpatient, ED or ad hoc encounter.
2. The system checks it has at least one signed note and a principal ICD-10 diagnosis.
3. The encounter is closed and `encounter-closed` is published.

## Branches

- **[1] an inpatient encounter**: it closes automatically when the stay is discharged. The principal diagnosis can be added up to 72 hours after; after that it is flagged.

## Errors facing the actor

- No signed note: "Sign a note before closing". The encounter stays open.
- No principal diagnosis: "Add the principal diagnosis before closing". The encounter stays open.

## Scenarios

### Scenario: outpatient closed

- **GIVEN** an outpatient encounter with a signed note and a principal diagnosis
- **WHEN** the @actor:physician closes it
- **THEN** it is closed and `encounter-closed` is published

### Scenario: no diagnosis

- **GIVEN** an ED encounter with a signed note and no principal diagnosis
- **WHEN** the @actor:physician closes it
- **THEN** the message "Add the principal diagnosis before closing" is shown and it stays open

### Scenario: inpatient closes on discharge

- **GIVEN** an inpatient encounter without principal diagnosis
- **WHEN** the stay is discharged
- **THEN** the encounter is closed, and the principal diagnosis can still be added for 72 hours
