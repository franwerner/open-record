title: Formulary prescribing
description: Only formulary drugs can be prescribed, unless an approved non-formulary request covers the drug for that patient.
components: hospital-backend
---
## Purpose

The P&T committee decides which drugs the network uses; exceptions are approved, time-limited and per patient.

## Rule

- Only drugs in the loaded formulary can be prescribed.
- A non-formulary drug can be prescribed for a patient only while an approved non-formulary request covers it: up to 7 days approved by the @actor:pharmacist on duty, longer only with the P&T chair's approval.

## Scenarios

### Scenario: formulary drug

- **GIVEN** a formulary drug
- **WHEN** a @actor:physician prescribes it
- **THEN** it is accepted

### Scenario: non-formulary without approval

- **GIVEN** a non-formulary drug and no approved request
- **WHEN** a @actor:physician prescribes it
- **THEN** it is refused and a non-formulary request is offered

### Scenario: approval expired

- **GIVEN** a request approved for 7 days, 8 days ago
- **WHEN** the drug is prescribed again for the patient
- **THEN** it is refused
