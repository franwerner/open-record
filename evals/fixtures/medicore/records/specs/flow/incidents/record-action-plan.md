title: Record an action plan
description: The patient safety officer records improvement actions, each with an owner and a due date.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Learning becomes change through owned, dated actions. Done by the @actor:patient-safety-officer.

## Main flow

1. The @actor:patient-safety-officer adds actions to an incident under review: description, owner (a staff member), due date.
2. The incident is in action-plan; each owner is notified in their inbox.

## Errors facing the actor

- An action without owner or due date: "Required: owner, due date". It is not added.

## Scenarios

### Scenario: plan recorded

- **GIVEN** an incident under review
- **WHEN** the @actor:patient-safety-officer adds two actions with owners and due dates
- **THEN** the incident is in action-plan and both owners are notified

### Scenario: missing owner

- **GIVEN** an action without owner
- **WHEN** it is added
- **THEN** the message "Required: owner" is shown
