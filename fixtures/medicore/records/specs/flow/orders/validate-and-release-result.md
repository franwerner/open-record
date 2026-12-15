title: Validate and release a result
description: A lab technician validates analyzer or manually entered results against ranges and flags, then releases them.
components: hospital-backend staff-web
initiated-by: lab-technician
---
## Purpose

Nothing reaches a clinician without a @actor:lab-technician validating it.

## Main flow

1. The @actor:lab-technician opens the results awaiting validation, ordered by priority.
2. Each result shows its value, unit, LOINC code, reference range, flags and the patient's previous value.
3. They release it; it becomes visible to clinicians and `result-released` is published.

## Branches

- **[1] a test with no analyzer connection**: the @actor:lab-technician enters the result manually, then validates it as any other.
- **[3] the result is critical**: notify-critical-result starts.

## Errors facing the actor

- No LOINC code: "This test has no LOINC code". Release is refused.

## Scenarios

### Scenario: released

- **GIVEN** an analyzer potassium result awaiting validation
- **WHEN** the @actor:lab-technician releases it
- **THEN** clinicians can see it and `result-released` is published

### Scenario: manual entry

- **GIVEN** a manual test
- **WHEN** the @actor:lab-technician enters and releases the value
- **THEN** it is released

### Scenario: critical

- **GIVEN** a potassium of 6.8 mmol/L
- **WHEN** it is released
- **THEN** the critical result notification starts
