title: Start an ED assessment
description: A physician takes the next patient from the queue, or a patient assigned to them, and starts the assessment; door-to-doctor time is recorded.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

The moment a doctor takes responsibility for an ED patient is clinically and operationally key: it ends the wait and sets door-to-doctor time. A @actor:physician or a @actor:resident-physician does it.

## Main flow

1. The @actor:physician chooses "take next patient", which gives them the first patient in ed-queue-order for their area, or opens a patient assigned to them.
2. The visit becomes in-assessment, with the @actor:physician as responsible clinician; the door-to-doctor time (arrival to this moment) is recorded and shown on the board.

## Edge cases

- Two physicians taking the next patient at the same moment get two different patients.

## Errors facing the actor

- No patient waiting: "No patients waiting in your area".

## Scenarios

### Scenario: takes next patient

- **GIVEN** an ESI 2 and an ESI 4 patient waiting
- **WHEN** a @actor:physician takes the next patient
- **THEN** the ESI 2 visit is in-assessment with them as responsible clinician and door-to-doctor time recorded

### Scenario: simultaneous take

- **GIVEN** two patients waiting
- **WHEN** two physicians take the next patient at the same moment
- **THEN** each gets a different patient

### Scenario: nobody waiting

- **GIVEN** no patient waiting in the area
- **WHEN** a @actor:physician takes the next patient
- **THEN** the message "No patients waiting in your area" is shown
