title: Follow ehr encounter events
description: An appointment becomes in progress when ehr publishes encounter-started and completed on encounter-closed; one still in progress at midnight is flagged for the clinician.
components: hospital-backend
initiated-by: clock
---
## Purpose

The visit starts when the clinician first opens or writes in the encounter, and ends when they close it; scheduling follows. Recorded as initiated by @actor:clock: the transitions are triggered by the internal events below, and the midnight check is timed.

## Trigger

`encounter-started` or `encounter-closed` published by ehr for the appointment's visit; and every day at midnight for appointments still in progress.

## Main flow

1. On `encounter-started`, the matching checked-in appointment becomes in progress.
2. On `encounter-closed`, the matching in-progress appointment becomes completed.
3. At midnight, every appointment still in progress is flagged for its clinician to close.

## Edge cases

- `encounter-opened`, published at check-in, does not change the appointment.
- The same event delivered twice changes the appointment once.
- A completed first specialist visit makes its referral attended.

## Scenarios

### Scenario: started

- **GIVEN** a checked-in appointment
- **WHEN** ehr publishes `encounter-started` for its visit
- **THEN** the appointment is in progress

### Scenario: check-in does not start

- **GIVEN** a booked appointment
- **WHEN** the patient checks in and ehr publishes `encounter-opened`
- **THEN** the appointment is checked-in, not in progress

### Scenario: completed

- **GIVEN** an in-progress appointment
- **WHEN** ehr publishes `encounter-closed` for its visit
- **THEN** the appointment is completed

### Scenario: referral attended

- **GIVEN** an in-progress first cardiology visit with a scheduled referral
- **WHEN** its encounter is closed
- **THEN** the appointment is completed and the referral is attended

### Scenario: still open at midnight

- **GIVEN** an appointment in progress since 17:00
- **WHEN** midnight passes
- **THEN** it is flagged for the clinician and stays in progress

### Scenario: duplicate event

- **GIVEN** an appointment already completed
- **WHEN** the same `encounter-closed` is delivered again
- **THEN** nothing changes
