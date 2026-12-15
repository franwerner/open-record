title: Assign a box and a physician
description: The ED charge nurse places a patient in a free box and can assign a physician; physicians can also take patients from the queue themselves.
components: hospital-backend staff-web
initiated-by: ed-charge-nurse
---
## Purpose

The @actor:ed-charge-nurse matches patients to boxes, and to physicians when needed, so the department flows.

## Main flow

1. The @actor:ed-charge-nurse picks a triaged patient and a free box; the box becomes occupied and the board shows the patient in it.
2. Optionally, they assign a @actor:physician; the patient appears at the top of that physician's list.

## Branches

- **[1] the patient is moved to another box**: the old box goes to cleaning and the new one becomes occupied.

## Errors facing the actor

- Box not free: "Box <name> is <occupied/cleaning/blocked>". Nothing changes.

## Scenarios

### Scenario: placed in a box

- **GIVEN** a triaged ESI 2 patient and a free box 4
- **WHEN** the @actor:ed-charge-nurse places them in box 4
- **THEN** box 4 is occupied and the board shows the patient there

### Scenario: physician assigned

- **GIVEN** a patient in box 4
- **WHEN** the @actor:ed-charge-nurse assigns a @actor:physician
- **THEN** the patient appears at the top of that physician's list

### Scenario: box moved

- **GIVEN** a patient in box 4 and a free box 7
- **WHEN** the @actor:ed-charge-nurse moves them to box 7
- **THEN** box 4 is cleaning and box 7 is occupied

### Scenario: box not free

- **GIVEN** box 3 in cleaning
- **WHEN** the @actor:ed-charge-nurse places a patient in it
- **THEN** the message "Box 3 is cleaning" is shown and nothing changes
