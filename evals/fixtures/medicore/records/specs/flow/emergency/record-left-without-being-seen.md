title: Record left without being seen
description: A receptionist or triage nurse records that a patient left after arrival or triage but before a physician saw them.
components: hospital-backend staff-web
initiated-by: receptionist triage-nurse
---
## Purpose

Patients who leave before being seen must leave the queue, and the department must be able to count them.

## Main flow

1. The @actor:receptionist or @actor:triage-nurse marks an arrived or triaged visit as left without being seen, with the time they noticed.
2. The visit closes as left-without-being-seen, the patient leaves the board and `ed-visit-closed` is published with that outcome.

## Errors facing the actor

- Visit already taken by a physician: the action is not offered; record-left-against-advice applies instead.

## Scenarios

### Scenario: left after triage

- **GIVEN** a triaged ESI 4 patient no longer in the waiting room
- **WHEN** the @actor:triage-nurse records left without being seen
- **THEN** the visit is closed with that outcome and leaves the board

### Scenario: not offered after assessment started

- **GIVEN** an in-assessment visit
- **WHEN** the @actor:receptionist looks for the action
- **THEN** it is not offered
