title: Inpatient stay lifecycle
description: A stay is pre-admitted for elective admissions, admitted, possibly on leave, and ends discharged, transferred-out or deceased.
components: hospital-backend
---
## Purpose

Defines where a patient is in their hospital stay.

## States and transitions

- new → pre-admitted (schedule-elective-admission)
- new → admitted (admit-patient, for an ED admission or a transfer in)
- pre-admitted → admitted (admit-patient on the day)
- pre-admitted → cancelled (the admissions @actor:receptionist cancels the pre-admission)
- admitted → on-leave (grant-leave-of-absence)
- on-leave → admitted (return-from-leave)
- admitted → discharged (discharge-inpatient, when the @actor:nurse confirms the patient has left)
- admitted → transferred-out (transfer to another network hospital)
- admitted → deceased (patient-deceased published)
- on-leave → deceased (patient-deceased published)

## Scenarios

### Scenario: elective admission

- **GIVEN** a pre-admitted stay
- **WHEN** the patient is admitted on the day
- **THEN** the stay is admitted

### Scenario: leave and return

- **GIVEN** an admitted stay
- **WHEN** leave is granted and the patient returns
- **THEN** the stay is admitted again

### Scenario: cannot discharge while on leave

- **GIVEN** a stay on leave
- **WHEN** someone tries to confirm discharge
- **THEN** it stays on leave

### Scenario: discharged is final

- **GIVEN** a discharged stay
- **WHEN** someone tries to grant leave
- **THEN** it stays discharged
