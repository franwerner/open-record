title: Request an inpatient admission
description: A physician requests admission with specialty, bed type and priority; the patient boards in the ED, awaiting a bed from the bed manager.
components: emergency inpatient staff-web
initiated-by: physician resident-physician
---
## Purpose

When an ED patient needs a hospital bed, a @actor:physician or @actor:resident-physician sends the request to the @actor:bed-manager; the patient stays in the ED until a bed is assigned.

## Main flow

1. The @actor:physician requests admission for an in-assessment or observation patient, with the admitting specialty, bed type and priority, and the provisional diagnosis.
2. The visit becomes awaiting-bed and `admission-requested` is published; inpatient puts the request on the @actor:bed-manager board. The ED board shows the patient as boarding, with time since the request.

## Errors facing the actor

- Specialty, bed type or priority missing: "Required: <list of missing fields>". Nothing is requested.

## Scenarios

### Scenario: admission requested

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician requests admission to internal medicine, general ward bed, urgent priority
- **THEN** the visit is awaiting-bed, the request reaches the @actor:bed-manager and the board shows boarding time

### Scenario: from observation

- **GIVEN** a patient in observation
- **WHEN** the @actor:physician requests admission
- **THEN** the visit is awaiting-bed

### Scenario: missing bed type

- **GIVEN** an in-assessment patient
- **WHEN** admission is requested without bed type
- **THEN** the message "Required: bed type" is shown and nothing is requested
