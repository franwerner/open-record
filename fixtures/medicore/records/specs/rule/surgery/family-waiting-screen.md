title: Family waiting screen shows no names
description: The surgical family waiting screen shows only a case code and the case stage.
components: hospital-backend staff-web
---
## Purpose

Families want to know where their relative is in the process; nobody else should learn who is being operated on.

## Rule

- Each case gets a case code given to the family.
- The family waiting screen shows only case code and stage (waiting, in the OR, in surgery, in recovery, back to ward, ready to go home).
- It never shows names, MRN, RUT, procedure or surgeon.
- It is served like the ED public screen, only to registered screen devices.

## Scenarios

### Scenario: screen content

- **GIVEN** a case with code Q-118 in surgery
- **WHEN** the family screen shows it
- **THEN** it shows "Q-118" and "in surgery" and nothing else

### Scenario: stage change

- **GIVEN** case Q-118 moving to recovery
- **WHEN** the stage changes
- **THEN** the screen shows "in recovery" for Q-118
