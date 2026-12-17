title: Record a root-cause analysis
description: For a sentinel event, the patient safety officer records the root-cause analysis within 45 days: causes, contributing factors and the resulting actions.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Sentinel events require a structured root-cause analysis. Recorded by the @actor:patient-safety-officer.

## Main flow

1. The @actor:patient-safety-officer records the analysis: timeline, root causes, contributing factors, and the actions it leads to (added to the action plan).
2. They mark it completed, with the date and team.

## Errors facing the actor

- No root cause recorded: "Record at least one root cause". It is not completed.

## Scenarios

### Scenario: completed

- **GIVEN** a sentinel wrong-site surgery reported 30 days ago
- **WHEN** the @actor:patient-safety-officer completes the analysis
- **THEN** it is completed within the 45 days

### Scenario: no cause

- **GIVEN** an analysis without root cause
- **WHEN** it is completed
- **THEN** the message "Record at least one root cause" is shown
