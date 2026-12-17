title: Correct a released result
description: A lab technician corrects a released result with a reason; the previous value stays visible and the result needs acknowledging again.
components: hospital-backend staff-web
initiated-by: lab-technician
---
## Purpose

A released result that turns out wrong must be corrected visibly, so nobody acts on the old value unawares.

## Main flow

1. The @actor:lab-technician opens a released or acknowledged result, enters the corrected value and the reason.
2. The result becomes corrected; the previous value stays visible as superseded; the responsible clinician is notified and must acknowledge again. `result-corrected` is published.

## Errors facing the actor

- No reason: "Give a reason for the correction". Nothing changes.

## Scenarios

### Scenario: corrected

- **GIVEN** an acknowledged glucose of 250 mg/dL
- **WHEN** the @actor:lab-technician corrects it to 150 mg/dL with a reason
- **THEN** 150 shows as current, 250 as superseded, and the clinician must acknowledge again

### Scenario: no reason

- **GIVEN** a released result
- **WHEN** it is corrected without reason
- **THEN** the message "Give a reason for the correction" is shown
