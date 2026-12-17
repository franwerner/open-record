title: Transfer between wards
description: A physician requests a ward transfer; the bed manager assigns a bed and the receiving nurse confirms arrival; a move to another network hospital discharges and opens a new linked stay.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Patients move as their needs change: to ICU, out of ICU, to a specialty ward, or to another hospital of the network. A @actor:physician or @actor:resident-physician requests a ward transfer; only a @actor:physician can request a transfer to another hospital.

## Main flow

1. The @actor:physician requests a transfer, with target specialty or ward, bed type and reason.
2. A pending ward-transfer request appears on the bed board; the @actor:bed-manager assigns a bed (assign-bed).
3. The receiving @actor:nurse confirms arrival (confirm-arrival-on-ward). The stay is unchanged.

## Branches

- **[1] the target is another hospital of the network**: the stay at this hospital closes as transferred-out when the patient leaves and `stay-transferred-out` is published; the receiving hospital accepts a transfer in linked to it.

## Errors facing the actor

- No reason or no bed type: "Required: <list of missing fields>". Nothing is requested.

## Scenarios

### Scenario: to ICU

- **GIVEN** an admitted patient on 3B
- **WHEN** the @actor:physician requests a transfer to ICU and a bed is assigned and arrival confirmed
- **THEN** the patient is in the ICU bed, in the same stay

### Scenario: to another network hospital

- **GIVEN** an admitted patient at Hospital A
- **WHEN** the @actor:physician requests transfer to Hospital B and the patient leaves
- **THEN** the Hospital A stay is transferred-out and Hospital B has a linked transfer-in request

### Scenario: reason missing

- **GIVEN** an admitted patient
- **WHEN** a transfer is requested without reason
- **THEN** the message "Required: reason" is shown
