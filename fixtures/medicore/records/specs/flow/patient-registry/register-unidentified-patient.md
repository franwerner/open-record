title: Register an unidentified patient
description: ED staff create a provisional record with a generated temporary name so care can start before the person is identified.
components: patient-registry staff-web
initiated-by: receptionist triage-nurse
---
## Purpose

Someone who cannot be identified (unconscious, confused, no documents) must be registered in seconds so care can start. The @actor:receptionist or @actor:triage-nurse does it.

## Main flow

1. The @actor:receptionist or @actor:triage-nurse enters sex, estimated age and arrival time; the registering site is filled in automatically.
2. The system generates the temporary name "Unknown Male <site code>-<sequence>" or "Unknown Female <site code>-<sequence>", where the sequence is 4 digits and restarts each day per site. It never resembles a real name.
3. The system creates a provisional record with an MRN and publishes `patient-registered`.

## Edge cases

- During a mass-casualty event, 20 unidentified registrations in a row are possible with no other field required than those in step 1.
- Two unidentified registrations at the same site on the same day never get the same temporary name.

## Errors facing the actor

- Sex, estimated age or arrival time missing: "Required: <list of missing fields>". Nothing is created.

## Scenarios

### Scenario: unidentified patient registered

- **GIVEN** an ED arrival at site H1 who cannot be identified
- **WHEN** the @actor:triage-nurse enters sex female, estimated age 40 and the arrival time
- **THEN** a provisional record named "Unknown Female H1-0001" is created with an MRN and `patient-registered` is published

### Scenario: mass casualty

- **GIVEN** 20 people arriving at once who cannot be identified
- **WHEN** the @actor:receptionist registers them one after another with only sex, estimated age and arrival time
- **THEN** 20 provisional records are created, each with a distinct temporary name

### Scenario: missing estimated age

- **GIVEN** an unidentified registration without estimated age
- **WHEN** it is submitted
- **THEN** the message "Required: estimated age" is shown and nothing is created
