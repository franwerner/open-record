title: Record a dose not given
description: The nurse records a dose as held (clinical reason), refused by the patient, or not given (drug unavailable, patient absent).
components: medication-administration nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

A dose not given is information: why matters as much as that.

## Main flow

1. The @actor:nurse opens a due or overdue dose and chooses held, refused or not given, with the reason.
2. The dose takes that state and the reason is recorded.

## Branches

- **[1] held or refused**: the prescriber is notified.

## Errors facing the actor

- No reason: "Give a reason". Nothing is recorded.

## Scenarios

### Scenario: held

- **GIVEN** a due antihypertensive with low blood pressure
- **WHEN** the @actor:nurse holds it with reason "SBP 85"
- **THEN** the dose is held and the prescriber is notified

### Scenario: refused

- **GIVEN** a due dose
- **WHEN** the patient refuses and the @actor:nurse records it
- **THEN** the dose is refused and the prescriber is notified

### Scenario: no reason

- **GIVEN** a due dose
- **WHEN** it is recorded as not given without reason
- **THEN** the message "Give a reason" is shown
