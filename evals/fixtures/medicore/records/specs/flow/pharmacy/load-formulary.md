title: Load the formulary
description: The system administrator loads formulary changes and local dose limits approved by the P&T committee, recording the approval.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

The formulary and local dose limits are clinical decisions of the P&T committee; the @actor:system-administrator loads them.

## Main flow

1. The @actor:system-administrator loads added, changed or removed formulary drugs and local dose limits, recording the P&T approval: date and reference.
2. The new formulary version applies to new prescriptions; existing orders keep their drug.

## Errors facing the actor

- No P&T approval recorded: "Record the P&T approval". Nothing is loaded.

## Scenarios

### Scenario: drug added

- **GIVEN** a P&T-approved new drug
- **WHEN** the @actor:system-administrator loads it with the approval
- **THEN** it can be prescribed

### Scenario: drug removed

- **GIVEN** a drug removed from the formulary with active orders
- **WHEN** the change is loaded
- **THEN** existing orders keep it and new prescriptions need a non-formulary request
