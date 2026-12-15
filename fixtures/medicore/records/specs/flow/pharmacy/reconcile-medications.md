title: Reconcile medications
description: At admission, transfer and discharge the physician reconciles the patient's medications (continue, change or stop each), and the ward pharmacist reviews the reconciliation.
components: hospital-backend staff-web
initiated-by: physician resident-physician pharmacist
---
## Purpose

Transitions of care are where medicines are lost or duplicated. Each transition reconciles the full list. Done by the @actor:physician or @actor:resident-physician, reviewed by the @actor:pharmacist.

## Main flow

1. At admission, ward transfer or discharge, the prescriber sees the patient's medication list: home medications recorded at admission, and current orders.
2. For each, they choose continue, change or stop, with a reason for changes and stops.
3. The reconciliation is signed and the resulting orders or take-home prescriptions are created.
4. The ward @actor:pharmacist reviews the signed reconciliation and records agreement or recommendations.

## Errors facing the actor

- A medication left without a decision: "Decide on every medication". Nothing is signed.

## Scenarios

### Scenario: admission

- **GIVEN** a patient admitted with 4 home medications
- **WHEN** the @actor:physician continues 2, changes 1 and stops 1 with reasons
- **THEN** the reconciliation is signed and the inpatient orders are created

### Scenario: pharmacist review

- **GIVEN** a signed discharge reconciliation
- **WHEN** the @actor:pharmacist reviews it
- **THEN** their agreement or recommendation is recorded on it

### Scenario: undecided item

- **GIVEN** a reconciliation with one medication undecided
- **WHEN** it is signed
- **THEN** the message "Decide on every medication" is shown
