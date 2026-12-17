title: Define shift types and coverage
description: The hr-scheduler defines each unit's shift types (cuarto turno day and night, 12 h physician days, 24 h residencies, on-site and de llamado on-call) and the minimum staff per shift and profession.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

Rotas are built from shift types and checked against coverage. Set by the @actor:hr-scheduler.

## Main flow

1. The @actor:hr-scheduler defines shift types for a unit: for nurses and nursing technicians the cuarto turno (day 08:00-20:00, night 20:00-08:00, in the pattern day, night, two days off); for physicians 12-hour day shifts and 24-hour residencies in the ED, ICU and maternity; on-site or de llamado on-call for anesthesiologists and surgeons, per service.
2. They set the minimum staff per shift type and profession.

## Scenarios

### Scenario: cuarto turno

- **GIVEN** ward 3B
- **WHEN** the @actor:hr-scheduler defines the cuarto turno with 4 nurses minimum per shift
- **THEN** 3B rotas use day and night shifts with that minimum

### Scenario: ED residency

- **GIVEN** the ED
- **WHEN** a 24-hour physician residency is defined
- **THEN** ED rotas can assign 24-hour physician shifts
