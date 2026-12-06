title: Late documentation of doses
description: A dose can be documented up to 4 hours after it was given; later documentation is still allowed but flagged 'late' for the ward head nurse; the real time is always recorded.
components: medication-administration
---
## Purpose

Doses are sometimes documented after the fact. The record must keep the real time, and very late documentation must be visible.

## Rule

- Every dose is recorded with the real time it was given, and the time it was documented.
- Documentation up to 4 hours after the real time is normal.
- Documentation more than 4 hours after the real time is allowed but flagged "late" and reviewed by the ward head nurse.

## Scenarios

### Scenario: within 4 hours

- **GIVEN** a dose given at 08:00
- **WHEN** the @actor:nurse documents it at 11:00
- **THEN** it shows given at 08:00, documented at 11:00, not flagged

### Scenario: after 4 hours

- **GIVEN** a dose given at 08:00
- **WHEN** it is documented at 12:30
- **THEN** it is flagged "late" for the ward head nurse
