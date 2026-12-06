title: Record a dose given to the wrong patient
description: When a dose is found to have gone to the wrong patient, the nurse marks it entered-in-error on the wrong patient's record, records it on the patient who received it, the physician is notified, and an incident opens automatically.
components: medication-administration incidents nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

A wrong-patient dose caught after the fact must be corrected on both records and reported, without hiding anything. Done by the @actor:nurse.

## Main flow

1. The @actor:nurse opens the dose recorded on the intended patient and marks it entered-in-error, reason "given to wrong patient".
2. They record the dose on the patient who actually received it, with the real time, marked "given in error, not ordered".
3. The responsible @actor:physician of the patient who received the dose is notified.
4. `wrong-patient-dose-recorded` is published, linking both records; an incident opens automatically in incidents.

## Errors facing the actor

- No patient chosen as recipient: "Choose the patient who received the dose". Nothing changes.

## Scenarios

### Scenario: corrected and reported

- **GIVEN** an insulin dose recorded for patient A but given to patient B
- **WHEN** the @actor:nurse records the correction
- **THEN** A's dose is entered-in-error, B shows insulin given in error at the real time, B's physician is notified and an incident is open

### Scenario: recipient missing

- **GIVEN** the correction started
- **WHEN** it is saved without recipient
- **THEN** the message "Choose the patient who received the dose" is shown
