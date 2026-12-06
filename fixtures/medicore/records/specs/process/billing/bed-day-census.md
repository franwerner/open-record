title: Bed-day census
description: At midnight each night, every occupied or held inpatient bed is charged as a bed-day by bed type.
components: billing inpatient
initiated-by: clock
---
## Purpose

Bed-days are charged from a fixed daily census. Triggered by @actor:clock.

## Trigger

Daily at midnight.

## Main flow

1. Every inpatient stay occupying or holding a bed at midnight is charged one bed-day at the tariff for its bed type (general ward, ICU, and others).

## Edge cases

- Running twice for the same midnight charges once.
- A patient admitted at 10:00 and discharged at 18:00 the same day is in no census and gets no bed-day.

## Scenarios

### Scenario: ICU bed-day

- **GIVEN** a patient in an ICU bed at midnight
- **WHEN** the census runs
- **THEN** one ICU bed-day is charged

### Scenario: same-day stay

- **GIVEN** a stay admitted and discharged on the same day
- **WHEN** the census runs
- **THEN** no bed-day is charged
