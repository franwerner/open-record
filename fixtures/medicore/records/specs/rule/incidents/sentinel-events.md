title: Sentinel events
description: Sentinel events, from the Superintendencia de Salud accreditation list, need a root-cause analysis within 45 days and are included in the monthly sentinel export.
components: hospital-backend
---
## Purpose

Sentinel events must be investigated in depth and reported to the health authority for accreditation.

## Rule

- Sentinel event types follow the Superintendencia de Salud accreditation list, for example: wrong-site surgery, retained foreign body after surgery, patient death from a medication error. The full list is reference data maintained by the patient safety officers; it is not yet transcribed.
- An incident marked as a sentinel event needs a root-cause analysis completed within 45 days of being reported.
- Sentinel events are included in the monthly export the @actor:patient-safety-officer submits.

## Scenarios

### Scenario: RCA due

- **GIVEN** a retained foreign body incident reported today
- **WHEN** it is marked sentinel
- **THEN** a root-cause analysis is due in 45 days

### Scenario: cannot close without RCA

- **GIVEN** a sentinel incident with no completed root-cause analysis
- **WHEN** the @actor:patient-safety-officer tries to close it
- **THEN** closing is refused

### Scenario: in export

- **GIVEN** a sentinel event in March
- **WHEN** the March export is produced
- **THEN** it is included
