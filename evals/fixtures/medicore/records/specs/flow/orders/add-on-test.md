title: Add a test to a specimen in the lab
description: A clinician adds a test to a specimen already received, within that test's stability window configured by the lab; the lab accepts or refuses.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

A test thought of later can often run on blood already drawn, sparing the patient another needle. Requested by the @actor:physician or @actor:resident-physician.

## Main flow

1. The clinician chooses a received specimen of the patient and a test compatible with its tube.
2. The system checks the test's stability window, configured by the lab, against the collection time.
3. The add-on is sent to the lab, where the @actor:lab-technician accepts it (it is processed like any test) or refuses it with a reason.

## Errors facing the actor

- Outside the stability window: "This specimen is too old for <test>; collect a new one". Nothing is requested.
- Incompatible tube: "<test> cannot be run on this specimen". Nothing is requested.

## Scenarios

### Scenario: within window

- **GIVEN** a serum specimen collected 4 hours ago and a test stable for 24 hours
- **WHEN** a @actor:physician adds it
- **THEN** the add-on is sent to the lab

### Scenario: too old

- **GIVEN** a specimen collected 30 hours ago and a test stable for 24 hours
- **WHEN** it is added
- **THEN** the message "This specimen is too old for <test>; collect a new one" is shown

### Scenario: lab refuses

- **GIVEN** an add-on sent to the lab
- **WHEN** the @actor:lab-technician refuses it for insufficient volume
- **THEN** the clinician is notified with the reason
