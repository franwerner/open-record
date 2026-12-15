title: Minimum coverage
description: Each unit has a minimum number of staff per shift and profession, set by the hr-scheduler; a rota below it cannot be published without a reason and is flagged.
components: hospital-backend
---
## Purpose

Safe staffing is a floor, not an average.

## Rule

- The @actor:hr-scheduler sets, per unit, shift type and profession, the minimum number of staff.
- A rota below the minimum for any shift is flagged; it can only be published with a reason per uncovered shift.
- A published shift that falls below the minimum (absence, swap) is flagged to the @actor:hr-scheduler.

## Scenarios

### Scenario: publish blocked

- **GIVEN** a minimum of 4 nurses on ward 3B night shifts and a rota with 3 on the 14th
- **WHEN** the @actor:hr-scheduler publishes without a reason
- **THEN** publishing is refused naming the 14th

### Scenario: absence

- **GIVEN** a published night with exactly 4 nurses
- **WHEN** one is recorded absent
- **THEN** the shift is flagged to the @actor:hr-scheduler
