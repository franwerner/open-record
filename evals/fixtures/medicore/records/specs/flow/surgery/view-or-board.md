title: View the OR board
description: Surgical staff see every room live: case, stage, delays, cases past their urgency target, and the next case.
components: hospital-backend staff-web
initiated-by: or-scheduler nurse surgeon anesthesiologist
---
## Purpose

The OR board is how the surgical unit runs the day. Used by the @actor:or-scheduler, @actor:nurse, @actor:surgeon and @actor:anesthesiologist.

## Main flow

1. The user opens the board for their hospital's OR suite.
2. Each room shows its state, current case and stage, time in stage, delay against plan, and next case with its readiness.
3. Urgent and emergency cases waiting are listed, flagged when past target.
4. The board updates by itself.

## Scenarios

### Scenario: room status

- **GIVEN** OR 2 with a case in surgery 30 minutes late
- **WHEN** the @actor:or-scheduler opens the board
- **THEN** OR 2 shows the case in surgery and 30 minutes delay

### Scenario: next case not ready

- **GIVEN** OR 3's next case without consent
- **WHEN** the board is shown
- **THEN** the next case shows not ready, naming the missing consent
