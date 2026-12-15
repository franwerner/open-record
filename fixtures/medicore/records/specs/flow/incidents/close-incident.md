title: Close an incident
description: The patient safety officer closes an incident once every action is done, disclosure is recorded where required and any root-cause analysis is complete; a no-harm or mild incident needing no action can be closed from review with a reason.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Closing says the response is complete. Done by the @actor:patient-safety-officer.

## Main flow

1. The @actor:patient-safety-officer records the lessons learned.
2. The system checks: all actions done; disclosure recorded for moderate, severe or death; root-cause analysis completed for a sentinel event.
3. The incident is closed.

## Branches

- **[1] a no-harm or mild incident under review that needs no action**: the @actor:patient-safety-officer closes it with a "no action needed" reason. Moderate, severe and death incidents always need an action plan.

## Errors facing the actor

- A condition missing: it is named ("2 actions open", "Disclosure not recorded", "Root-cause analysis not completed"). It stays open.
- "No action needed" on a moderate, severe or death incident: "An action plan is required for this severity". It stays open.

## Scenarios

### Scenario: closed

- **GIVEN** a mild incident with all actions done
- **WHEN** the @actor:patient-safety-officer closes it with lessons learned
- **THEN** it is closed

### Scenario: no action needed

- **GIVEN** a no-harm incident under review
- **WHEN** the @actor:patient-safety-officer closes it with reason "no action needed"
- **THEN** it is closed

### Scenario: moderate needs plan

- **GIVEN** a moderate incident under review
- **WHEN** closing with "no action needed" is attempted
- **THEN** the message "An action plan is required for this severity" is shown

### Scenario: disclosure missing

- **GIVEN** a moderate incident without disclosure
- **WHEN** closing is attempted
- **THEN** the message "Disclosure not recorded" is shown
