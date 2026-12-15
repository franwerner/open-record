title: Manage a nursing care plan
description: A nurse sets nursing problems, goals and interventions for a patient and evaluates them each shift.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse
---
## Purpose

The care plan says what nursing is doing for the patient and whether it works.

## Main flow

1. The @actor:nurse adds a nursing problem with its goal and interventions.
2. Each shift, the responsible @actor:nurse evaluates every active problem: progressing, achieved or not achieved, with a note.
3. A problem marked achieved is closed; its history stays.

## Errors facing the actor

- A problem without a goal: "Add a goal". Nothing is saved.

## Scenarios

### Scenario: problem added

- **GIVEN** an admitted patient at high fall risk
- **WHEN** the @actor:nurse adds "risk of falls" with goal and interventions
- **THEN** it is an active problem on the care plan

### Scenario: evaluated and closed

- **GIVEN** an active problem
- **WHEN** the @actor:nurse evaluates it as achieved
- **THEN** it is closed and its history stays

### Scenario: no goal

- **GIVEN** a new problem without goal
- **WHEN** the @actor:nurse saves it
- **THEN** the message "Add a goal" is shown
