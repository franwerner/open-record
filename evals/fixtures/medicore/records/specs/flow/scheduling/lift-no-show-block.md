title: Lift a no-show block
description: A receptionist lifts a patient's portal self-booking block early, with a mandatory reason.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

A no-show block can be unfair (a no-show caused by the clinic, an emergency). The @actor:receptionist can lift it.

## Main flow

1. The @actor:receptionist opens a patient blocked for no-shows and chooses Lift block, with a reason.
2. The block ends immediately and the reason is recorded.

## Errors facing the actor

- No reason: "A reason is required to lift the block". The block stays.

## Scenarios

### Scenario: block lifted

- **GIVEN** a patient blocked for no-shows
- **WHEN** the @actor:receptionist lifts the block with a reason
- **THEN** the patient can self-book in the portal again and the reason is recorded

### Scenario: reason missing

- **GIVEN** a blocked patient
- **WHEN** the @actor:receptionist lifts the block without a reason
- **THEN** the message "A reason is required to lift the block" is shown and the block stays
