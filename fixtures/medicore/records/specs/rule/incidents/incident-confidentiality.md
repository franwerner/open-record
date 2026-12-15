title: Incident confidentiality
description: Only the hospital's patient safety officer, its medical director and, read-only after review starts, the head of the unit involved can see an incident; staff named in it cannot; incidents never appear in the clinical record, the timeline or the portal.
components: hospital-backend
---
## Purpose

Incidents are about learning, not blame; they must not leak into the record or to the people named in them.

## Rule

- An incident can be seen by:
  - the @actor:patient-safety-officer of the hospital where it happened;
  - that hospital's medical director (a role);
  - the head of the unit involved (a role), read-only, once review has started.
- A staff member named in an incident cannot see it, unless they hold one of the roles above for it.
- Incidents never appear in the clinical record, the patient timeline or the portal.

## Scenarios

### Scenario: other hospital

- **GIVEN** an incident at Hospital A
- **WHEN** the @actor:patient-safety-officer of Hospital B searches for it
- **THEN** it is not found

### Scenario: unit head before review

- **GIVEN** a reported incident not yet under review
- **WHEN** the unit head opens incidents
- **THEN** it is not shown

### Scenario: named staff

- **GIVEN** an incident naming a @actor:nurse
- **WHEN** that @actor:nurse looks for it
- **THEN** it is not shown

### Scenario: not in timeline

- **GIVEN** an incident about a patient
- **WHEN** a @actor:physician opens that patient's timeline
- **THEN** the incident is not there
