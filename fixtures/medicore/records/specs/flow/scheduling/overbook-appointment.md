title: Overbook an appointment (sobrecupo)
description: A clinician authorises an extra appointment beyond their slots, at most 3 per session.
components: hospital-backend staff-web
initiated-by: physician
---
## Purpose

Clinicians sometimes need to see a patient in a full session. Only the clinician authorises a sobrecupo, and the number per session is capped.

## Main flow

1. The @actor:physician authorises a sobrecupo for a patient in one of their sessions.
2. The appointment is created as booked, marked as sobrecupo, without occupying a slot.

## Edge cases

- At most 3 sobrecupos per session: the third is allowed, the fourth is refused.

## Errors facing the actor

- Fourth sobrecupo in a session: "This session already has 3 sobrecupos". Nothing is booked.
- Requested by anyone other than the session's clinician: the action is not offered.

## Scenarios

### Scenario: sobrecupo authorised

- **GIVEN** a full session with no sobrecupos
- **WHEN** the @actor:physician authorises one
- **THEN** an appointment marked sobrecupo is booked and no slot changes

### Scenario: cap reached

- **GIVEN** a session with 3 sobrecupos
- **WHEN** the @actor:physician authorises a fourth
- **THEN** the message "This session already has 3 sobrecupos" is shown and nothing is booked

### Scenario: receptionist cannot overbook

- **GIVEN** a full session
- **WHEN** a @actor:receptionist looks for a sobrecupo action
- **THEN** none is offered
