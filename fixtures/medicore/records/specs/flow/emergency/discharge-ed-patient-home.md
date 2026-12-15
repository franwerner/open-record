title: Discharge an ED patient home
description: A physician records discharge diagnosis, instructions and prescriptions; the ED visit closes as discharged and the box goes to cleaning.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Most ED patients go home. The @actor:physician or @actor:resident-physician closes the visit with what the patient needs to know.

## Main flow

1. The @actor:physician opens an in-assessment or observation visit and records the discharge diagnosis and the instructions for the patient; prescriptions are written through pharmacy if needed.
2. The visit becomes discharged, the discharge time is recorded, the patient leaves the board and their box goes to cleaning. `ed-visit-closed` is published with outcome discharged.

## Errors facing the actor

- No discharge diagnosis: "Enter the discharge diagnosis". The visit stays open.

## Scenarios

### Scenario: discharged

- **GIVEN** an in-assessment patient in box 4
- **WHEN** the @actor:physician records diagnosis and instructions and discharges them
- **THEN** the visit is discharged, the patient leaves the board, box 4 is cleaning and `ed-visit-closed` is published

### Scenario: from observation

- **GIVEN** a patient in observation for 6 hours
- **WHEN** the @actor:physician discharges them
- **THEN** the visit is discharged

### Scenario: diagnosis missing

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician discharges without a diagnosis
- **THEN** the message "Enter the discharge diagnosis" is shown and the visit stays open
