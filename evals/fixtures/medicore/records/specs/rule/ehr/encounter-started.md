title: Encounter started
description: encounter-started is published exactly once per encounter, the first time a physician or resident opens or writes in it.
components: hospital-backend
---
## Purpose

Encounters open automatically at arrival, admission or check-in, before any clinician sees the patient. Other modules need to know when care actually starts.

## Rule

- The first time a @actor:physician or @actor:resident-physician opens an encounter or writes in it, `encounter-started` is published for it.
- It is published exactly once per encounter; later openings or writings publish nothing.
- Openings by other roles (nurses, receptionists) do not start the encounter.

## Scenarios

### Scenario: physician opens

- **GIVEN** an outpatient encounter opened at check-in
- **WHEN** the @actor:physician opens it from the worklist
- **THEN** `encounter-started` is published

### Scenario: once only

- **GIVEN** an encounter already started
- **WHEN** a @actor:resident-physician writes a note in it
- **THEN** nothing is published

### Scenario: nurse does not start

- **GIVEN** an encounter opened at check-in
- **WHEN** a @actor:nurse records vitals in it
- **THEN** `encounter-started` is not published
