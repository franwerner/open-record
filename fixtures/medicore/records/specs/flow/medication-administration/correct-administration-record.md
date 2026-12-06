title: Correct an administration record
description: The nurse who recorded a dose marks it entered-in-error with a reason; it stays visible struck through.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

A dose recorded by mistake must stop counting without disappearing.

## Main flow

1. The @actor:nurse who recorded the dose marks it entered-in-error with a reason.
2. It shows struck through with the reason; the scheduled dose is due again if still within its window.

## Errors facing the actor

- No reason: "Give a reason". Nothing changes.
- Not the nurse who recorded it: the action is not offered.

## Scenarios

### Scenario: corrected

- **GIVEN** a dose recorded on the wrong order
- **WHEN** the @actor:nurse marks it entered-in-error with a reason
- **THEN** it shows struck through and the dose is due again

### Scenario: other nurse

- **GIVEN** a dose recorded by another @actor:nurse
- **WHEN** a @actor:nurse looks for the action
- **THEN** none is offered
