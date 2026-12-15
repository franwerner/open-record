title: Return from leave
description: A nurse records the patient's return from leave; the stay is admitted again and the bed occupied.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse
---
## Purpose

The return closes the leave and restarts ward care.

## Main flow

1. The @actor:nurse records that the patient is back, with the time.
2. The stay is admitted again and the held bed is occupied.

## Errors facing the actor

- Stay not on leave: the action is not offered.

## Scenarios

### Scenario: returned

- **GIVEN** a patient on leave
- **WHEN** the @actor:nurse records their return
- **THEN** the stay is admitted and the bed occupied

### Scenario: not on leave

- **GIVEN** an admitted patient not on leave
- **WHEN** the @actor:nurse looks for the return action
- **THEN** none is offered
