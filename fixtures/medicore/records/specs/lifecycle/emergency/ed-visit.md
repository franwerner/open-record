title: ED visit lifecycle
description: An ED visit moves from pre-arrival or arrival through triage, assessment and observation to one of its closing outcomes.
components: hospital-backend
---
## Purpose

Defines where a patient is in their ED stay. "Ley de Urgencia certified" and "payment pending" are flags on a visit, not states.

## States and transitions

- new → pre-arrival (register-ambulance-pre-arrival, or a transfer from another hospital of the network)
- new → arrived (register-ed-arrival)
- pre-arrival → arrived (the patient arrives and is linked to the pre-arrival)
- pre-arrival → cancelled (the @actor:triage-nurse cancels a pre-arrival that will not come)
- arrived → triaged (triage-patient, with ESI, or START in mass-casualty mode)
- triaged → in-assessment (a @actor:physician takes the patient or is assigned and starts the assessment)
- in-assessment → observation (move-to-observation)
- in-assessment → awaiting-bed (request-inpatient-admission)
- observation → awaiting-bed (request-inpatient-admission)
- awaiting-bed → admitted (the patient leaves the ED for the assigned bed)
- in-assessment → discharged (discharge-ed-patient-home)
- observation → discharged (discharge-ed-patient-home)
- in-assessment → transferred (transfer-to-another-hospital)
- observation → transferred (transfer-to-another-hospital)
- awaiting-bed → transferred (transfer-to-another-hospital)
- arrived → left-without-being-seen (record-left-without-being-seen, or the patient arrives at another network hospital)
- triaged → left-without-being-seen (record-left-without-being-seen, or the patient arrives at another network hospital)
- in-assessment → left-without-being-seen (the patient arrives at another network hospital)
- observation → left-without-being-seen (the patient arrives at another network hospital)
- awaiting-bed → left-without-being-seen (the patient arrives at another network hospital)
- in-assessment → left-against-advice (record-left-against-advice)
- observation → left-against-advice (record-left-against-advice)
- in-assessment → deceased (patient-deceased published while the visit is open)
- observation → deceased (patient-deceased published while the visit is open)
- triaged → deceased (patient-deceased published while the visit is open)
- awaiting-bed → deceased (patient-deceased published while the visit is open)

## Scenarios

### Scenario: walk-in to discharge

- **GIVEN** an arrived visit
- **WHEN** it is triaged, assessed and discharged
- **THEN** it passes arrived, triaged, in-assessment and discharged

### Scenario: ambulance pre-arrival linked

- **GIVEN** a pre-arrival for an incoming ambulance
- **WHEN** the patient arrives and is linked
- **THEN** the visit is arrived

### Scenario: admitted after boarding

- **GIVEN** a visit awaiting a bed
- **WHEN** the patient leaves the ED for the assigned bed
- **THEN** the visit is admitted

### Scenario: left without being seen

- **GIVEN** a triaged visit
- **WHEN** the patient leaves before a physician sees them
- **THEN** the visit is left-without-being-seen

### Scenario: discharged cannot go back

- **GIVEN** a discharged visit
- **WHEN** anyone tries to move it to observation
- **THEN** it stays discharged

### Scenario: untriaged patient cannot be assessed

- **GIVEN** an arrived visit not yet triaged
- **WHEN** a @actor:physician tries to start the assessment
- **THEN** the visit stays arrived
