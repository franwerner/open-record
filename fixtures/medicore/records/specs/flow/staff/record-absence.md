title: Record a same-day absence
description: The hr-scheduler records a same-day absence so the shift is flagged at once; electronic sick leave also arrives nightly from the ERP.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

A shift left empty today cannot wait for tonight's ERP file. The @actor:hr-scheduler records the absence at once.

## Main flow

1. The @actor:hr-scheduler records an absence for a staff member: type, start and end.
2. Their shifts in that period are removed from the rota and flagged for replacement; who-is-on-duty changes immediately.

## Branches

- **[1] the same absence later arrives from the ERP**: it is matched, not duplicated.

## Scenarios

### Scenario: same-day

- **GIVEN** a nurse calling in sick for tonight's night shift
- **WHEN** the @actor:hr-scheduler records the absence
- **THEN** tonight's shift is flagged and the nurse is no longer on duty

### Scenario: ERP duplicate

- **GIVEN** a recorded absence
- **WHEN** the ERP file brings the same sick leave
- **THEN** it is matched to the existing absence
