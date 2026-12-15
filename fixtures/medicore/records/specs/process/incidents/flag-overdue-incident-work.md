title: Flag overdue incident work
description: Incidents not reviewed within 7 days, overdue actions, and root-cause analyses not completed within 45 days are flagged to the patient safety officer.
components: hospital-backend
initiated-by: clock
---
## Purpose

Deadlines in patient safety are tracked by the system. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

| Item | Due | Flagged to |
|---|---|---|
| Incident not under review | 7 days after reported | the @actor:patient-safety-officer |
| Action not done | its due date | the @actor:patient-safety-officer and the owner |
| Sentinel root-cause analysis not completed | 45 days after reported | the @actor:patient-safety-officer |

Each item is flagged once and clears when done.

## Scenarios

### Scenario: review overdue

- **GIVEN** an incident reported 7 days ago, not under review
- **WHEN** the job runs
- **THEN** the @actor:patient-safety-officer is flagged

### Scenario: RCA overdue

- **GIVEN** a sentinel event reported 45 days ago without completed analysis
- **WHEN** the job runs
- **THEN** the @actor:patient-safety-officer is flagged
