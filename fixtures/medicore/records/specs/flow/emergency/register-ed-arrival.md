title: Register an ED arrival
description: A receptionist or triage nurse finds or registers the patient, records arrival mode and chief complaint, and opens an ED visit with a ticket number.
components: emergency patient-registry staff-web
initiated-by: receptionist triage-nurse
---
## Purpose

Every ED stay starts here, fast, before anything is known about payment or even identity.

## Main flow

1. The @actor:receptionist or @actor:triage-nurse finds the patient as search-patient describes, or registers them, unidentified if needed.
2. They record the arrival mode (walk-in, ambulance or police) and the chief complaint in the patient's words.
3. An ED visit opens as arrived, with the arrival time and a ticket number, and `ed-visit-arrived` is published. The patient appears on the tracking board waiting for triage.

## Branches

- **[1] a pre-arrival matches**: the @actor:triage-nurse links the arrival to the pre-arrival instead of opening a new visit.
- **[1] the patient already has an open ED visit at this hospital**: that visit opens instead, as one-active-ed-visit requires.

## Errors facing the actor

- No chief complaint: "Enter the chief complaint". Nothing is created.

## Scenarios

### Scenario: walk-in registered

- **GIVEN** a registered patient walking in
- **WHEN** the @actor:receptionist records walk-in and chief complaint "chest pain"
- **THEN** an arrived ED visit with a ticket number appears on the board waiting for triage

### Scenario: unidentified arrival

- **GIVEN** an unconscious person brought by police
- **WHEN** the @actor:triage-nurse registers them as unidentified and records the arrival
- **THEN** a provisional record and an arrived ED visit are created

### Scenario: pre-arrival linked

- **GIVEN** a pre-arrival for an incoming ambulance
- **WHEN** the patient arrives and the @actor:triage-nurse links them
- **THEN** the pre-arrival becomes the arrived visit and no second visit is created

### Scenario: chief complaint missing

- **GIVEN** an arrival without chief complaint
- **WHEN** it is submitted
- **THEN** the message "Enter the chief complaint" is shown and nothing is created
