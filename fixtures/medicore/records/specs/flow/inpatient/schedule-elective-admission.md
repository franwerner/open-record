title: Schedule an elective admission
description: An admissions clerk creates a pre-admission with planned date, specialty, bed type and requesting physician; a bed is reserved the day before at 14:00.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

Planned admissions (surgery, procedures, planned treatment) are known ahead; the admissions @actor:receptionist records them so a bed is ready on the day.

## Main flow

1. The admissions @actor:receptionist enters the patient, planned admission date, specialty, bed type and the requesting @actor:physician.
2. A pre-admitted stay is created. The day before the planned date, at 14:00, a bed is reserved for it (reserve-elective-beds).

## Branches

- **[2] the pre-admission is cancelled**: the @actor:receptionist cancels it; a reserved bed becomes available.

## Errors facing the actor

- Planned date in the past: "The planned date must be today or later". Nothing is created.
- Patient already admitted or pre-admitted for an overlapping date: "This patient already has a stay for that date". Nothing is created.

## Scenarios

### Scenario: pre-admission created

- **GIVEN** a patient needing a planned admission next Monday
- **WHEN** the @actor:receptionist records it with specialty, bed type and requesting @actor:physician
- **THEN** a pre-admitted stay for Monday is created

### Scenario: cancelled

- **GIVEN** a pre-admitted stay with a reserved bed
- **WHEN** the @actor:receptionist cancels it
- **THEN** the stay is cancelled and the bed is available

### Scenario: past date

- **GIVEN** a planned date of yesterday
- **WHEN** the pre-admission is submitted
- **THEN** the message "The planned date must be today or later" is shown
