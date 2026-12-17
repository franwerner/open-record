title: Incident lifecycle
description: An incident is reported, under review within 7 days, gets an action plan, and is closed when actions, required disclosure and any root-cause analysis are done.
components: hospital-backend
---
## Purpose

Defines where an incident is in its handling.

## States and transitions

- new → reported (report-incident, or open-automatic-incidents)
- reported → under-review (review-incident by the @actor:patient-safety-officer)
- under-review → action-plan (record-action-plan)
- under-review → closed (close-incident with a recorded "no action needed" reason; only for no-harm or mild incidents)
- action-plan → closed (close-incident, when every action is done, open disclosure is recorded for moderate, severe or death, and the root-cause analysis is completed for a sentinel event)

## Scenarios

### Scenario: full path

- **GIVEN** a reported incident
- **WHEN** it is reviewed, an action plan is recorded and the actions are done
- **THEN** it can be closed

### Scenario: actions pending

- **GIVEN** an incident with one action open
- **WHEN** the @actor:patient-safety-officer tries to close it
- **THEN** it stays in action-plan
