title: Reverse a recorded death
description: The him-officer reverses a death recorded in error, with a mandatory reason; a registry death needs the registry's retraction first.
components: patient-registry staff-web
initiated-by: him-officer
---
## Purpose

A death recorded in error blocks care and communication with a living person. The @actor:him-officer reverses it, with an audited reason.

## Main flow

1. The @actor:him-officer opens a deceased record, chooses Reverse death and enters a reason.
2. The record becomes active, the reversal is audited with the reason, and `patient-death-reversed` is published.

## Branches

- **[1] the death was pushed by @actor:national-health-id**: the reversal is only possible after the registry has retracted it.

## Errors facing the actor

- No reason: "A reason is required to reverse a death". Nothing changes.
- Registry death not retracted: "Only the national registry can retract this death". Nothing changes.

## Scenarios

### Scenario: local death reversed

- **GIVEN** a record marked deceased by a @actor:physician
- **WHEN** the @actor:him-officer reverses it with a reason
- **THEN** the record is active, the reversal and reason are audited and `patient-death-reversed` is published

### Scenario: reason missing

- **GIVEN** a deceased record
- **WHEN** the @actor:him-officer reverses it without a reason
- **THEN** the message "A reason is required to reverse a death" is shown and the record stays deceased

### Scenario: registry death not retracted

- **GIVEN** a death pushed by @actor:national-health-id and not retracted
- **WHEN** the @actor:him-officer tries to reverse it
- **THEN** the message "Only the national registry can retract this death" is shown and the record stays deceased

### Scenario: registry death retracted

- **GIVEN** a death pushed by @actor:national-health-id and later retracted
- **WHEN** the @actor:him-officer reverses it with a reason
- **THEN** the record is active
