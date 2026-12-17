title: Manage the problem list
description: A physician or resident adds SNOMED CT coded problems and resolves them.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

The problem list is the patient's summary across all encounters.

## Main flow

1. The @actor:physician or @actor:resident-physician adds a problem, choosing a SNOMED CT concept, with onset date if known.
2. Later they resolve it, with a resolution date.

## Errors facing the actor

- The same active SNOMED concept already on the list: "This problem is already active". Nothing is added.

## Scenarios

### Scenario: problem added

- **GIVEN** a patient with type 2 diabetes
- **WHEN** the @actor:physician adds the SNOMED CT concept for it
- **THEN** it is an active problem shown with its Spanish description

### Scenario: duplicate

- **GIVEN** an active problem for type 2 diabetes
- **WHEN** a @actor:resident-physician adds the same concept
- **THEN** the message "This problem is already active" is shown
