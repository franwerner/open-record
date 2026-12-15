title: Transfer to another hospital
description: After a phone call, a physician records the accepting hospital, accepting physician and time of acceptance; the visit closes as transferred, and a network hospital gets a pre-arrival automatically.
components: hospital-backend staff-web
initiated-by: physician
---
## Purpose

Patients are transferred to any hospital, in the network or public. Acceptance is agreed by phone and then recorded.

## Main flow

1. After the phone call, the @actor:physician records the accepting hospital, the accepting physician, the time of acceptance, the reason and the transport.
2. When the patient leaves, the visit becomes transferred, the box goes to cleaning and `ed-visit-closed` is published with outcome transferred.

## Branches

- **[1] the accepting hospital is in the network**: a pre-arrival is created automatically on that hospital's ED board, with the patient's identity, the reason and the expected time.

## Errors facing the actor

- Accepting hospital, accepting physician or time of acceptance missing: "Required: <list of missing fields>". Nothing changes.

## Scenarios

### Scenario: transfer to a public hospital

- **GIVEN** an in-assessment patient and a public hospital that accepted by phone
- **WHEN** the @actor:physician records the acceptance and the patient leaves
- **THEN** the visit is transferred and `ed-visit-closed` is published

### Scenario: transfer within the network

- **GIVEN** an in-assessment patient at Hospital A and acceptance by Hospital B of the network
- **WHEN** the @actor:physician records the acceptance
- **THEN** a pre-arrival for the patient appears on Hospital B's ED board

### Scenario: acceptance details missing

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician records a transfer without accepting physician
- **THEN** the message "Required: accepting physician" is shown and nothing changes
