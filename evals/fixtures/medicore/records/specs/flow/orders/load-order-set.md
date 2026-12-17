title: Load an institutional order set
description: The system administrator loads an order set defined by the clinical committee, recording the committee approval.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

Institutional order sets are clinical decisions; a clinical committee defines them and the @actor:system-administrator loads them.

## Main flow

1. The @actor:system-administrator enters or updates an order set (name, tests, default priorities) and records the committee approval: date and reference.
2. The set is available to all clinicians; a replaced version is kept for history.

## Errors facing the actor

- No committee approval recorded: "Record the committee approval". Nothing is loaded.

## Scenarios

### Scenario: set loaded

- **GIVEN** a committee-approved "sepsis" set
- **WHEN** the @actor:system-administrator loads it with the approval
- **THEN** clinicians can order it

### Scenario: no approval

- **GIVEN** a new set
- **WHEN** the @actor:system-administrator loads it without approval
- **THEN** the message "Record the committee approval" is shown
