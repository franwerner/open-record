title: Flag long waits for a physician
description: Patients past the ESI door-to-doctor target are flagged on the board: ESI 1 immediate, ESI 2 10 min, ESI 3 60 min, ESI 4 120 min, ESI 5 240 min.
components: hospital-backend
initiated-by: clock
---
## Purpose

Shows the @actor:ed-charge-nurse who has waited longer than their priority allows. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Every triaged visit not yet taken by a physician whose time since arrival exceeds its ESI target is flagged "long wait" on the board:

| ESI | Target from arrival to physician |
|---|---|
| 1 | immediate: flagged as soon as triaged without a physician |
| 2 | 10 minutes |
| 3 | 60 minutes |
| 4 | 120 minutes |
| 5 | 240 minutes |

2. The flag clears when a physician starts the assessment.

## Edge cases

- While mass-casualty mode is on, START patients are not flagged.

## Scenarios

### Scenario: ESI 2 wait exceeded

- **GIVEN** an ESI 2 patient who arrived 11 minutes ago, not yet taken
- **WHEN** the job runs
- **THEN** the visit shows "long wait"

### Scenario: ESI 1 without physician

- **GIVEN** a patient just triaged ESI 1 with no physician
- **WHEN** the job runs
- **THEN** the visit shows "long wait"

### Scenario: within target

- **GIVEN** an ESI 3 patient who arrived 59 minutes ago
- **WHEN** the job runs
- **THEN** no flag is shown
