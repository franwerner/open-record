title: Move a patient to ED observation
description: A physician moves an assessed patient to the ED observation area, for at most 24 hours, flagged at 20 hours.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Some patients need hours of monitoring before a disposition. The ED observation area holds them for at most 24 hours. A @actor:physician or a @actor:resident-physician moves them there.

## Main flow

1. The @actor:physician moves an in-assessment patient to observation, with the reason.
2. The visit becomes observation, the observation start time is recorded, and the board shows the time left out of 24 hours.

## Errors facing the actor

- No reason: "Give the reason for observation". Nothing changes.

## Scenarios

### Scenario: moved to observation

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician moves them to observation with a reason
- **THEN** the visit is in observation and the board shows 24 hours left

### Scenario: reason missing

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician moves them without a reason
- **THEN** the message "Give the reason for observation" is shown
