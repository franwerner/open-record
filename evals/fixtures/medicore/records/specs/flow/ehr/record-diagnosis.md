title: Record a diagnosis
description: A physician or resident records ICD-10 diagnoses on an encounter, one of them principal.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Encounter diagnoses are what the encounter was about; they are needed to close it and for reporting and billing.

## Main flow

1. The @actor:physician or @actor:resident-physician adds an ICD-10 MINSAL diagnosis to an encounter.
2. They mark one diagnosis as principal; any others are secondary.

## Branches

- **[1] an inpatient encounter already closed by discharge**: the principal diagnosis can still be added up to 72 hours after the discharge.

## Errors facing the actor

- A second principal diagnosis: "This encounter already has a principal diagnosis". The new one is saved as secondary only if the user confirms.

## Scenarios

### Scenario: principal diagnosis

- **GIVEN** an open ED encounter
- **WHEN** the @actor:physician adds an ICD-10 code as principal
- **THEN** it is the encounter's principal diagnosis

### Scenario: after inpatient discharge

- **GIVEN** an inpatient encounter closed by discharge 30 hours ago
- **WHEN** the @actor:physician adds the principal diagnosis
- **THEN** it is saved

### Scenario: second principal

- **GIVEN** an encounter with a principal diagnosis
- **WHEN** another is added as principal
- **THEN** the message "This encounter already has a principal diagnosis" is shown
