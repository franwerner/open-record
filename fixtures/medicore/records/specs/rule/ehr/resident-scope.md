title: What residents can do
description: In the ED, inpatient and scheduling flows a resident can do everything a physician can, except certify Ley de Urgencia, authorise sobrecupo and transfer to another hospital; a resident's discharge order needs the attending's co-signature.
components: ehr emergency inpatient scheduling pharmacy
---
## Purpose

Residents carry much of the clinical work under supervision. This rule says where their authority stops.

## Rule

- In ED, inpatient, scheduling and pharmacy flows, a @actor:resident-physician can do everything a @actor:physician can, except:
  - certify a Ley de Urgencia activation;
  - authorise a sobrecupo;
  - transfer a patient to another hospital;
  - prescribe an estupefaciente on receta cheque, which only an attending can sign.
- A discharge order signed by a @actor:resident-physician takes effect only once the attending @actor:physician has co-signed it.
- Every note a @actor:resident-physician signs needs co-signature, as resident-co-signature requires.

## Scenarios

### Scenario: resident discharges from ED

- **GIVEN** an in-assessment ED patient
- **WHEN** a @actor:resident-physician discharges them home
- **THEN** the visit is discharged

### Scenario: resident cannot certify

- **GIVEN** an in-assessment ED patient
- **WHEN** a @actor:resident-physician looks for the Ley de Urgencia certification
- **THEN** it is not offered

### Scenario: resident cannot overbook

- **GIVEN** a full session
- **WHEN** a @actor:resident-physician looks for the sobrecupo action
- **THEN** it is not offered

### Scenario: resident cannot transfer out

- **GIVEN** an admitted patient
- **WHEN** a @actor:resident-physician requests a transfer to another hospital
- **THEN** the request is refused
