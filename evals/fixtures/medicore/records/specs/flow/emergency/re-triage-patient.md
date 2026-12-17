title: Re-triage a patient
description: A nurse reassesses a waiting patient; any change of level needs a reason and is audited; START patients are re-triaged to ESI after mass-casualty mode ends.
components: hospital-backend staff-web
initiated-by: triage-nurse
---
## Purpose

Waiting patients are reassessed at the intervals retriage-intervals sets, and their priority follows their condition.

## Main flow

1. The @actor:triage-nurse opens a triaged visit not yet taken by a physician and records new vital signs.
2. They keep the level or change it; a change needs a reason.
3. The reassessment time resets the re-triage interval, and the queue position follows the new level. Every change of level is audited.

## Branches

- **[2] the visit has a START category from mass-casualty mode, and the mode is off**: the @actor:triage-nurse must assign an ESI level.

## Errors facing the actor

- Level changed without a reason: "Give a reason for the change". Nothing is saved.

## Scenarios

### Scenario: level kept

- **GIVEN** an ESI 3 patient due for re-triage
- **WHEN** the @actor:triage-nurse records new vitals and keeps ESI 3
- **THEN** the interval restarts from now

### Scenario: level raised

- **GIVEN** an ESI 4 patient whose condition worsened
- **WHEN** the @actor:triage-nurse changes them to ESI 2 with a reason
- **THEN** the patient moves up the queue, leaves the waiting room, and the change is audited

### Scenario: START to ESI after mass-casualty mode

- **GIVEN** mass-casualty mode just deactivated and a yellow START patient waiting
- **WHEN** the @actor:triage-nurse re-triages them
- **THEN** an ESI level is required and replaces the START category

### Scenario: change without reason

- **GIVEN** an ESI 3 patient
- **WHEN** the @actor:triage-nurse changes them to ESI 4 without a reason
- **THEN** the message "Give a reason for the change" is shown and the level stays 3
