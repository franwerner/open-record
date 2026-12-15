title: Flag cases not ready
description: 24 hours before a scheduled case, any missing pre-anesthetic assessment, consent or site marking is flagged to the OR scheduler and the surgeon.
components: hospital-backend
initiated-by: clock
---
## Purpose

Missing items found on the day cause cancellations; found a day earlier, they can be fixed. Triggered by @actor:clock.

## Trigger

Every minute, for cases scheduled to start in 24 hours.

## Main flow

1. For each case starting in 24 hours, case-readiness is checked except fasting.
2. Each missing item is flagged once to the @actor:or-scheduler and the @actor:surgeon.

## Scenarios

### Scenario: missing consent

- **GIVEN** a case tomorrow at 08:00 without consent
- **WHEN** it is 08:00 today
- **THEN** the @actor:or-scheduler and @actor:surgeon are flagged "consent missing"

### Scenario: all present

- **GIVEN** a case with assessment, consent and marking
- **WHEN** the check runs
- **THEN** nothing is flagged
