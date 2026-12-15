title: View the incident dashboard
description: The patient safety officer and the medical director see their hospital's incidents by unit, type, severity and status, with overdue reviews, actions and root-cause analyses.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Patterns only show across incidents. The @actor:patient-safety-officer and the medical director (a role) see their hospital's picture.

## Main flow

1. The user opens the dashboard for their hospital.
2. Incidents are shown by unit, type, severity, status and period, with overdue reviews, overdue actions and root-cause analyses due.

## Scenarios

### Scenario: by unit

- **GIVEN** 12 falls on ward 3B this quarter
- **WHEN** the @actor:patient-safety-officer filters by type fall
- **THEN** ward 3B shows 12

### Scenario: own hospital only

- **GIVEN** incidents at Hospitals A and B
- **WHEN** the Hospital A @actor:patient-safety-officer opens the dashboard
- **THEN** only Hospital A incidents are shown
