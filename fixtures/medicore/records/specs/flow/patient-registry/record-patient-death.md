title: Record a patient's death
description: A physician records the date and time of death; the record becomes deceased and patient-deceased is published.
components: patient-registry staff-web ehr
initiated-by: physician
---
## Purpose

A death must be recorded once, by a doctor, so every module can stop acting as if the person were alive. The @actor:physician records it.

## Main flow

1. The @actor:physician enters the date and time of death and the death certificate data, and signs the death certificate with their advanced electronic signature (FEA).
2. The record becomes deceased, the signed death certificate is stored in the record, and `patient-deceased` is published. Cancelling appointments, stopping reminders and closing portal access are done by those modules on that event and are specified in their own domains.

## Branches

- **[1] the record is provisional**: the death is recorded the same way and the record becomes deceased.

## Errors facing the actor

- Time of death in the future: "Time of death cannot be in the future". Nothing changes.

## Scenarios

### Scenario: death recorded

- **GIVEN** an active record
- **WHEN** the @actor:physician enters the date and time of death and confirms
- **THEN** the record is deceased and `patient-deceased` is published

### Scenario: unidentified person dies

- **GIVEN** a provisional record
- **WHEN** the @actor:physician records the death
- **THEN** the record is deceased

### Scenario: future time of death

- **GIVEN** an active record
- **WHEN** the @actor:physician enters a time of death one hour from now
- **THEN** the message "Time of death cannot be in the future" is shown and the record stays active
