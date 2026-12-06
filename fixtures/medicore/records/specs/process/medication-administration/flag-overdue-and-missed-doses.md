title: Flag overdue and missed doses
description: Doses past their window are flagged overdue to the nurse and the ward head nurse; at missed (2 h, 1 h for time-critical) the head nurse and the prescriber are notified.
components: medication-administration
initiated-by: clock
---
## Purpose

A late or missed dose must reach someone who can act. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. A due dose whose on-time window has closed becomes overdue; the responsible @actor:nurse and the ward head nurse are notified.
2. An overdue dose reaching missed (2 hours after due, 1 hour for time-critical drugs) becomes missed; the ward head nurse and the prescriber are notified.

## Edge cases

- Each notification is sent once per dose.

## Scenarios

### Scenario: overdue

- **GIVEN** a routine dose due at 14:00 not given
- **WHEN** it is 15:01
- **THEN** it is overdue and the @actor:nurse and head nurse are notified

### Scenario: missed time-critical

- **GIVEN** an antibiotic due at 14:00 not given
- **WHEN** it is 15:00
- **THEN** it is missed and the head nurse and prescriber are notified
