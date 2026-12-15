title: Activate mass-casualty mode
description: The ED physician on duty or the ED charge nurse switches the ED to mass-casualty mode: START triage, rapid unidentified registration, re-triage timers suspended.
components: hospital-backend staff-web
initiated-by: physician resident-physician ed-charge-nurse
---
## Purpose

In a mass-casualty event the ED changes how it works. The @actor:physician or @actor:resident-physician on duty, or the @actor:ed-charge-nurse, switches the system with it.

## Main flow

1. The @actor:physician on duty or @actor:ed-charge-nurse activates mass-casualty mode for their hospital's ED, with a description of the event.
2. While it is on, at that ED:
   - triage uses START (red, yellow, green, black) instead of ESI;
   - unidentified registration needs only the fields register-unidentified-patient requires;
   - re-triage intervals are suspended;
   - the tracking board shows the mass-casualty view, grouped by START category.

## Errors facing the actor

- Mode already on: the current activation, who made it and when are shown.

## Scenarios

### Scenario: activated

- **GIVEN** normal operation at Hospital A's ED
- **WHEN** the @actor:ed-charge-nurse activates mass-casualty mode
- **THEN** new triages at Hospital A ask for START, re-triage timers stop and the board shows the mass-casualty view

### Scenario: other hospitals unaffected

- **GIVEN** mass-casualty mode on at Hospital A
- **WHEN** a @actor:triage-nurse triages at Hospital B
- **THEN** ESI is asked for

### Scenario: already on

- **GIVEN** mass-casualty mode already on
- **WHEN** a @actor:physician tries to activate it
- **THEN** the current activation is shown with who made it and when
