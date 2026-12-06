title: Schedule doses
description: When an order becomes active or a new version is verified, its doses are scheduled at standard administration times (or the ICU unit's times); a held or discontinued order's future doses are cancelled.
components: medication-administration
initiated-by: clock
---
## Purpose

MAR knows when each dose is due because orders are turned into scheduled doses. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

A medication order becoming active or emergency-active, a new version verified, or an order held, discontinued or completed.

## Main flow

1. For an active order, doses are scheduled at the standard administration times for its frequency (or the ICU unit's own times), for the next 48 hours, and extended as time passes.
2. For a new version, future doses of the old version are cancelled and the new ones scheduled.
3. For a held, discontinued or completed order, future doses are cancelled; doses already given are unchanged.

## Edge cases

- PRN orders get no scheduled doses.
- The same event twice schedules once.

## Scenarios

### Scenario: scheduled

- **GIVEN** an every-8-hours order verified at 10:00 on a general ward
- **WHEN** it becomes active
- **THEN** doses are scheduled at 14:00, 22:00 and 06:00

### Scenario: discontinued

- **GIVEN** an order with 4 future doses
- **WHEN** it is discontinued
- **THEN** the 4 doses are cancelled

### Scenario: PRN

- **GIVEN** a PRN order
- **WHEN** it becomes active
- **THEN** no dose is scheduled
