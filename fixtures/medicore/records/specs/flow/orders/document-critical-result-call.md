title: Document a critical result call
description: The lab technician or radiologist records the phone call of a critical result: who was called, when, and the read-back.
components: hospital-backend staff-web
initiated-by: lab-technician radiologist
---
## Purpose

A critical result is communicated by phone with read-back, and the call must be documented. Done by the @actor:lab-technician for lab values and the @actor:radiologist for imaging findings.

## Main flow

1. The caller records who they reached, the time, and that the recipient read the value back correctly.
2. The call is attached to the result.

## Errors facing the actor

- Read-back not confirmed: "Confirm the read-back, or record that it failed". Nothing is saved.

## Scenarios

### Scenario: call documented

- **GIVEN** a critical potassium
- **WHEN** the @actor:lab-technician records the call to the ordering physician with read-back confirmed
- **THEN** the call is attached to the result

### Scenario: read-back missing

- **GIVEN** a critical finding
- **WHEN** the @actor:radiologist saves the call without read-back
- **THEN** the message "Confirm the read-back, or record that it failed" is shown
