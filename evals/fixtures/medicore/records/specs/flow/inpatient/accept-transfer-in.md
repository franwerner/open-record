title: Accept a transfer in
description: The bed manager accepts a patient from another hospital, network or external, creating a pending admission request linked to the previous stay when it is a network hospital.
components: hospital-backend staff-web
initiated-by: bed-manager
---
## Purpose

Patients come from other hospitals, ours or not. The @actor:bed-manager accepts them into the bed queue.

## Main flow

1. The @actor:bed-manager records the sending hospital, sending @actor:physician, reason, required bed type and expected arrival.
2. A pending admission request of kind transfer-in appears on the bed board.

## Branches

- **[1] the sending hospital is in the network**: the request is linked to the patient's stay there, which will close as transferred-out.

## Errors facing the actor

- Sending hospital, bed type or expected arrival missing: "Required: <list of missing fields>". Nothing is created.

## Scenarios

### Scenario: external transfer accepted

- **GIVEN** a call from a public hospital
- **WHEN** the @actor:bed-manager records the transfer in
- **THEN** a pending transfer-in request appears on the bed board

### Scenario: network transfer linked

- **GIVEN** a patient admitted at Hospital A
- **WHEN** the @actor:bed-manager at Hospital B accepts their transfer
- **THEN** the request at Hospital B is linked to the Hospital A stay

### Scenario: missing bed type

- **GIVEN** a transfer in without bed type
- **WHEN** it is submitted
- **THEN** the message "Required: bed type" is shown
