title: Freeze the next day's OR list
description: At 14:00 each day, the next day's OR list is frozen; afterwards only the OR scheduler can change it.
components: hospital-backend
initiated-by: clock
---
## Purpose

Wards, pharmacy, CSSD and patients plan around the next day's list. Triggered by @actor:clock.

## Trigger

Daily at 14:00.

## Main flow

1. The next day's list is frozen.
2. After the freeze, only the @actor:or-scheduler can schedule, move or cancel cases for that day, except emergency and urgent insertions; changes are highlighted.

## Scenarios

### Scenario: frozen

- **GIVEN** tomorrow's list
- **WHEN** it is 14:00
- **THEN** a @actor:surgeon can no longer postpone a case on it

### Scenario: scheduler change

- **GIVEN** a frozen list
- **WHEN** the @actor:or-scheduler moves a case
- **THEN** it moves and is highlighted as a post-freeze change
