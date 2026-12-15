title: Rota visibility
description: Staff see their own shifts and their unit's rota; the who-is-on-duty view is visible to all clinical staff.
components: hospital-backend staff-web nurse-mobile
---
## Purpose

People need to know their shifts and their colleagues'; everyone clinical needs to know who to call.

## Rule

- A staff member sees their own shifts and the rota of each unit they belong to.
- The who-is-on-duty view is visible to all clinical staff.
- The @actor:hr-scheduler sees the rotas they build.

## Scenarios

### Scenario: own unit

- **GIVEN** a @actor:nurse on ward 3B
- **WHEN** they open rotas
- **THEN** they see their shifts and the 3B rota, not 4A's

### Scenario: on duty

- **GIVEN** any clinician
- **WHEN** they open who is on duty
- **THEN** they see it for every unit
