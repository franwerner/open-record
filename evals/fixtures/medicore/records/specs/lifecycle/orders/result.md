title: Result lifecycle
description: A lab result awaits validation, is released, can be corrected keeping its history, and is acknowledged; a correction after acknowledgement needs a new acknowledgement.
components: hospital-backend
---
## Purpose

Defines when a result can be seen, changed and considered read.

## States and transitions

- new → awaiting-validation (an analyzer result arrives, or a @actor:lab-technician enters a manual result)
- awaiting-validation → released (validate-and-release-result)
- released → acknowledged (review-and-acknowledge-results)
- released → corrected (correct-released-result)
- acknowledged → corrected (correct-released-result)
- corrected → acknowledged (review-and-acknowledge-results of the corrected value)

## Scenarios

### Scenario: released and acknowledged

- **GIVEN** a result awaiting validation
- **WHEN** it is released and the @actor:physician acknowledges it
- **THEN** it is acknowledged

### Scenario: correction after acknowledgement

- **GIVEN** an acknowledged result
- **WHEN** the @actor:lab-technician corrects it
- **THEN** it is corrected and needs a new acknowledgement

### Scenario: unreleased not visible

- **GIVEN** a result awaiting validation
- **WHEN** the @actor:physician opens the patient's results
- **THEN** it is not shown
