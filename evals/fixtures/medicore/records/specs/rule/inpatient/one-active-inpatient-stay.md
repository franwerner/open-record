title: One active inpatient stay per patient
description: A patient has at most one open inpatient stay across the network; moving to another network hospital closes the stay and opens a new linked one.
components: hospital-backend
---
## Purpose

A patient is in one bed at a time, and their stay must be unambiguous.

## Rule

- A patient has at most one inpatient stay that is admitted or on leave, across all 4 hospitals.
- Moving to another network hospital discharges the patient at the first site as transferred-out and opens a new stay at the second, linked to the first.

## Scenarios

### Scenario: second admission refused

- **GIVEN** a patient admitted at Hospital A
- **WHEN** an admissions @actor:receptionist at Hospital A tries to admit them again
- **THEN** the admission is refused and the open stay is shown

### Scenario: network transfer links stays

- **GIVEN** a patient admitted at Hospital A and transferred to Hospital B
- **WHEN** they are admitted at Hospital B
- **THEN** the Hospital A stay is transferred-out and the Hospital B stay is linked to it
