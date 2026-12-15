title: Mark a box ready
description: A nurse marks a box ready after cleaning; it becomes free on the board.
components: hospital-backend staff-web
initiated-by: nurse ed-charge-nurse
---
## Purpose

A box that was left is not usable until it is cleaned. A @actor:nurse or the @actor:ed-charge-nurse says when it is.

## Main flow

1. The @actor:nurse or @actor:ed-charge-nurse marks a box in cleaning as ready.
2. The box becomes free and can be assigned.

## Errors facing the actor

- Box not in cleaning: the action is not offered.

## Scenarios

### Scenario: box ready

- **GIVEN** box 4 in cleaning
- **WHEN** a @actor:nurse marks it ready
- **THEN** box 4 is free

### Scenario: occupied box

- **GIVEN** an occupied box
- **WHEN** a @actor:nurse looks for the ready action
- **THEN** none is offered
