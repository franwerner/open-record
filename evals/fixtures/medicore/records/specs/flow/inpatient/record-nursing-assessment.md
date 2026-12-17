title: Record a nursing assessment
description: A nurse records the admission assessment and the scheduled Braden and Downton reassessments.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Risk assessments drive prevention of pressure ulcers and falls, on the schedule nursing-assessment-schedule sets.

## Main flow

1. The @actor:nurse opens the assessment that is due: the admission assessment, or a Braden or Downton reassessment.
2. They record each item of the scale; the total and the risk level are computed.
3. The next due time is set 72 hours later.

## Errors facing the actor

- An item left unscored: "Score every item". Nothing is saved.

## Scenarios

### Scenario: admission assessment

- **GIVEN** a patient just admitted
- **WHEN** the @actor:nurse records Braden and Downton
- **THEN** both totals and risk levels are saved and the next ones are due in 72 hours

### Scenario: incomplete scale

- **GIVEN** a Braden assessment with one item unscored
- **WHEN** the @actor:nurse saves it
- **THEN** the message "Score every item" is shown
