title: Plan a discharge
description: A physician sets or changes the expected discharge date, shown on the bed board.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Knowing who leaves tomorrow is how the @actor:bed-manager plans today. A @actor:physician or @actor:resident-physician sets the date.

## Main flow

1. The @actor:physician sets or changes the expected discharge date of an admitted patient.
2. The bed board shows it.

## Errors facing the actor

- Date in the past: "The expected discharge date must be today or later". Nothing is saved.

## Scenarios

### Scenario: date set

- **GIVEN** an admitted patient
- **WHEN** the @actor:physician sets the expected discharge for tomorrow
- **THEN** the bed board shows tomorrow for that bed

### Scenario: past date

- **GIVEN** an admitted patient
- **WHEN** the @actor:physician sets yesterday
- **THEN** the message "The expected discharge date must be today or later" is shown
