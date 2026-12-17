title: Code a discharge for GRD
description: Within 7 days of discharge the him-officer codes the stay (ICD-10 diagnoses, ICD-9-CM procedures); the 3M IR-GRD grouper assigns the GRD.
components: hospital-backend integration staff-web
initiated-by: him-officer
---
## Purpose

GRD agreements pay by diagnosis-related group, which requires coded discharges. Done by the @actor:him-officer.

## Main flow

1. The @actor:him-officer opens a discharged stay with its diagnoses and operative notes.
2. They code the principal and secondary diagnoses in ICD-10 and the procedures in ICD-9-CM.
3. The coded stay is sent to the 3M IR-GRD grouper through the integration adapter; the GRD and its weight are stored on the stay.

## Edge cases

- Coding is due 7 days after discharge; it is flagged to the @actor:him-officer at day 5.

## Errors facing the actor

- No principal diagnosis: "Code the principal diagnosis". Nothing is grouped.
- Grouper unavailable or no answer within 15 seconds: "Grouper unavailable; the stay will be grouped automatically". The coding is saved and the stay waits in the pending-grouping queue, retried every hour.

## Scenarios

### Scenario: grouped

- **GIVEN** a discharged stay
- **WHEN** the @actor:him-officer codes it and sends it to the grouper
- **THEN** the GRD and weight are stored

### Scenario: grouper down

- **GIVEN** the grouper unreachable
- **WHEN** the coding is sent
- **THEN** the coding is saved and "Grouper unavailable; try again later" is shown
