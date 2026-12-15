title: Mark the surgical site
description: The surgeon or resident marks the site on the patient and records it for procedures with laterality.
components: hospital-backend staff-web
initiated-by: surgeon resident-physician
---
## Purpose

Marking prevents wrong-site surgery. Done by the @actor:surgeon or a @actor:resident-physician of the team.

## Main flow

1. The marker confirms the procedure and side with the patient, marks the site, and records it with who and when.

## Errors facing the actor

- Side recorded differs from the request: "The request says <side>". Nothing is recorded.

## Scenarios

### Scenario: marked

- **GIVEN** a left knee case
- **WHEN** the @actor:surgeon marks the left knee and records it
- **THEN** the marking is recorded with who and when

### Scenario: side mismatch

- **GIVEN** a left knee case
- **WHEN** right is recorded
- **THEN** the message "The request says left" is shown
