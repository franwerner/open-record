title: Bed assignment constraints
description: An assigned bed matches the requested bed type, the patient's isolation and the room's sex; rooms are single-sex except in ICU and pediatrics.
components: hospital-backend
---
## Purpose

A wrong bed puts patients at risk (isolation) or breaks their dignity (mixed-sex rooms).

## Rule

- The bed must be of the requested bed type.
- Rooms are single-sex, except in ICU and pediatrics: a bed in a room already occupied by patients of the other sex cannot be assigned.
- A patient in contact, droplet or airborne isolation, provisional or confirmed, can only be assigned a bed compatible with that isolation: a single room, or a room cohorting patients with the same isolation.

## Scenarios

### Scenario: mixed-sex room refused

- **GIVEN** a general-ward room with a male patient
- **WHEN** the @actor:bed-manager assigns its free bed to a female patient
- **THEN** the assignment is refused

### Scenario: ICU exempt

- **GIVEN** an ICU room with a male patient
- **WHEN** the @actor:bed-manager assigns its free bed to a female patient
- **THEN** the bed is assigned

### Scenario: isolation needs compatible room

- **GIVEN** a patient in airborne isolation and a free bed in a shared room with a non-isolated patient
- **WHEN** the @actor:bed-manager assigns it
- **THEN** the assignment is refused

### Scenario: wrong bed type

- **GIVEN** a request for an ICU bed
- **WHEN** the @actor:bed-manager assigns a general-ward bed
- **THEN** the assignment is refused
