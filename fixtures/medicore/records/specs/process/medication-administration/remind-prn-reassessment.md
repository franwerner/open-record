title: Remind PRN reassessment
description: When a PRN dose's reassessment falls due (30 min IV/IM/SC, 60 min oral and others), the nurse is reminded until it is recorded.
components: medication-administration nurse-mobile
initiated-by: clock
---
## Purpose

PRN effect is only known if someone reassesses. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Each PRN dose whose reassessment time has come shows as due on the @actor:nurse worklist and sends one push reminder.
2. The reminder clears when the effect is recorded.

## Scenarios

### Scenario: oral reassessment

- **GIVEN** an oral PRN dose given at 10:00
- **WHEN** it is 11:00
- **THEN** the @actor:nurse is reminded to reassess

### Scenario: cleared

- **GIVEN** a reassessment reminder
- **WHEN** the @actor:nurse records the effect
- **THEN** the reminder clears
