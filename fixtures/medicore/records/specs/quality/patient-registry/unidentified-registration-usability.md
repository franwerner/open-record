title: Unidentified registration usability
description: A trained triage nurse registers one unidentified patient in 30 seconds or less, and 20 in a row in 10 minutes or less.
components: patient-registry staff-web
qualifies: specs/flow/patient-registry/register-unidentified-patient.md
---
## Purpose

In the ED, and above all in a mass-casualty event, registration must not delay care.

## Scenarios

### Scenario: one registration

- **GIVEN** a trained @actor:triage-nurse at the ED
- **WHEN** they register one unidentified patient
- **THEN** it takes 30 seconds or less
- **MEASURE** time from opening the form to the record created, per participant
- **VERIFIED-IN** manual — usability testing before go-live

### Scenario: mass casualty

- **GIVEN** a trained @actor:triage-nurse
- **WHEN** they register 20 unidentified patients in a row
- **THEN** it takes 10 minutes or less in total
- **MEASURE** total time for 20 registrations, per participant
- **VERIFIED-IN** manual — usability testing before go-live
