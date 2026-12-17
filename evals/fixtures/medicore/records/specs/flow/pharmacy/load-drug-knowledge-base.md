title: Load the drug knowledge base release
description: Each month the system administrator loads the FDB MedKnowledge release after a pharmacist sign-off, through the same release flow as terminologies.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

Interaction, dose and renal checks come from FDB MedKnowledge, licensed as data files and updated monthly. A new release changes alerts, so a @actor:pharmacist signs it off first.

## Main flow

1. The @actor:system-administrator uploads the monthly FDB release and records the @actor:pharmacist sign-off.
2. It becomes the current release for safety checks; the previous release is kept.

## Errors facing the actor

- No pharmacist sign-off: "Record the pharmacist sign-off". Nothing is loaded.

## Scenarios

### Scenario: release loaded

- **GIVEN** a new FDB release signed off by a @actor:pharmacist
- **WHEN** the @actor:system-administrator loads it
- **THEN** safety checks use it

### Scenario: no sign-off

- **GIVEN** a new FDB release
- **WHEN** it is loaded without sign-off
- **THEN** the message "Record the pharmacist sign-off" is shown
