title: Deactivate mass-casualty mode
description: The ED physician on duty or the ED charge nurse ends mass-casualty mode; patients still waiting with a START category are listed for re-triage to ESI.
components: hospital-backend staff-web
initiated-by: physician resident-physician ed-charge-nurse
---
## Purpose

When the event is over the ED goes back to normal, and every patient triaged with START needs an ESI level. The @actor:physician or @actor:resident-physician on duty, or the @actor:ed-charge-nurse, ends the mode.

## Main flow

1. The @actor:physician on duty or @actor:ed-charge-nurse deactivates mass-casualty mode.
2. Triage goes back to ESI and re-triage intervals resume.
3. Every waiting patient with a START category is listed on the board as due for re-triage to ESI.

## Scenarios

### Scenario: deactivated

- **GIVEN** mass-casualty mode on with 5 waiting patients triaged by START
- **WHEN** the @actor:physician on duty deactivates it
- **THEN** triage asks for ESI again and the 5 patients are listed as due for re-triage to ESI

### Scenario: already assessed patients unaffected

- **GIVEN** a START patient already in assessment
- **WHEN** the mode is deactivated
- **THEN** they are not listed for re-triage
