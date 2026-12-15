title: Assign a bed
description: The bed manager assigns a bed to a pending admission request (ED, elective, transfer in or ward transfer) within the bed-assignment constraints; admission-bed-assigned is published.
components: hospital-backend staff-web
initiated-by: bed-manager
---
## Purpose

The @actor:bed-manager matches every bed need, whatever its origin, to a bed that fits.

## Main flow

1. The @actor:bed-manager opens a pending admission request on the bed board: ED admission, elective admission, transfer in, or ward transfer.
2. They choose an available bed. The system checks bed-assignment-constraints.
3. The bed becomes assigned, the request becomes bed-assigned, and `admission-bed-assigned` is published with ward and bed.

## Branches

- **[2] reassigning**: the @actor:bed-manager moves a bed-assigned request to another bed; the first bed becomes available and `admission-bed-assigned` is published again with the new bed.

## Errors facing the actor

- Bed violates a constraint: the constraint is named ("Room has a male patient", "Patient in airborne isolation needs a single or cohort room", "Bed type is general ward, ICU requested"). Nothing is assigned.
- Bed no longer available: "Bed <name> is <state>". Nothing is assigned.

## Scenarios

### Scenario: ED admission gets a bed

- **GIVEN** a pending ED admission request for a general-ward bed
- **WHEN** the @actor:bed-manager assigns ward 3B bed 12
- **THEN** the bed is assigned, the request is bed-assigned and `admission-bed-assigned` is published with 3B-12

### Scenario: reassigned

- **GIVEN** a request assigned to 3B-12
- **WHEN** the @actor:bed-manager moves it to 3B-14
- **THEN** 3B-12 is available, 3B-14 is assigned and `admission-bed-assigned` is published with 3B-14

### Scenario: constraint refused

- **GIVEN** a female patient and a free bed in a general-ward room with a male patient
- **WHEN** the @actor:bed-manager assigns it
- **THEN** the message "Room has a male patient" is shown and nothing is assigned
