title: Scheduled dose lifecycle
description: A scheduled dose becomes due, then given, held, refused or not given; if nothing happens it becomes overdue and then missed; a given dose can be marked entered-in-error.
components: medication-administration
---
## Purpose

Defines what happened to every dose an order called for.

## States and transitions

- new → scheduled (schedule-doses)
- scheduled → due (its on-time window opens)
- scheduled → cancelled (the order is held or discontinued)
- due → given (administer-dose)
- due → held (record-dose-not-given, held with a clinical reason)
- due → refused (record-dose-not-given, refused by the patient)
- due → not-given (record-dose-not-given, drug unavailable or patient absent)
- due → overdue (its on-time window closes)
- due → cancelled (the order is held or discontinued)
- overdue → given (administer-dose, late)
- overdue → held (record-dose-not-given)
- overdue → refused (record-dose-not-given)
- overdue → not-given (record-dose-not-given)
- overdue → missed (2 hours after due, 1 hour for time-critical drugs)
- missed → given (late documentation of a dose that was given)
- given → entered-in-error (correct-administration-record)

## Scenarios

### Scenario: given on time

- **GIVEN** a due dose
- **WHEN** the @actor:nurse records it as given
- **THEN** it is given

### Scenario: missed

- **GIVEN** an overdue routine dose due 2 hours ago
- **WHEN** the time passes
- **THEN** it is missed

### Scenario: late documentation

- **GIVEN** a missed dose that was actually given on time
- **WHEN** the @actor:nurse documents it with the real time
- **THEN** it is given

### Scenario: cancelled cannot be given

- **GIVEN** a cancelled dose
- **WHEN** the @actor:nurse tries to give it
- **THEN** it stays cancelled
