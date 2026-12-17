title: Register an ambulance pre-arrival
description: The triage nurse types in a phoned or radioed ambulance notice with ETA, estimated ESI and a short description; it shows on the board until the patient arrives.
components: hospital-backend staff-web
initiated-by: triage-nurse
---
## Purpose

The ED prepares a box and a team before the ambulance arrives. Notices come by phone or radio; there is no electronic feed in this phase.

## Main flow

1. The @actor:triage-nurse enters the expected arrival time, estimated ESI, a short description and, if known, the patient's identity.
2. A pre-arrival visit appears on the tracking board with a countdown to the expected time.

## Branches

- **[2] the ambulance will not come**: the @actor:triage-nurse cancels the pre-arrival and it leaves the board.

## Errors facing the actor

- No expected arrival time or no estimated ESI: "Enter the expected time and estimated ESI". Nothing is created.

## Scenarios

### Scenario: pre-arrival shown

- **GIVEN** a radio notice of a cardiac arrest arriving in 8 minutes
- **WHEN** the @actor:triage-nurse enters it with estimated ESI 1
- **THEN** a pre-arrival shows on the board with an 8-minute countdown

### Scenario: pre-arrival cancelled

- **GIVEN** a pre-arrival on the board
- **WHEN** the @actor:triage-nurse cancels it
- **THEN** it leaves the board

### Scenario: missing ETA

- **GIVEN** a notice without expected time
- **WHEN** it is submitted
- **THEN** the message "Enter the expected time and estimated ESI" is shown
