title: Complete an incident action
description: An action's owner marks it done with evidence; they see only their action, not the incident.
components: hospital-backend staff-web
initiated-by: nurse physician pharmacist
---
## Purpose

Actions are done by people across the hospital, for example a @actor:nurse, @actor:physician or @actor:pharmacist, who need to see their task without seeing the confidential incident.

## Main flow

1. The owner opens the action in their list: description and due date only.
2. They mark it done with evidence (a note or a document).

## Errors facing the actor

- No evidence: "Add evidence". It is not marked done.

## Scenarios

### Scenario: done

- **GIVEN** an action "update fall-risk signage on 3B" owned by a @actor:nurse
- **WHEN** they mark it done with a photo
- **THEN** it is done

### Scenario: incident hidden

- **GIVEN** an action owned by a @actor:pharmacist
- **WHEN** they open it
- **THEN** they see the action, not the incident
