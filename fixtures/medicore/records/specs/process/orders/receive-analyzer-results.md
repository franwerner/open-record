title: Receive analyzer results
description: HL7 results from lab analyzers become results awaiting validation, matched by specimen barcode, coded in LOINC and flagged.
components: hospital-backend integration
initiated-by: lab-analyzer
---
## Purpose

@actor:lab-analyzer instruments send results automatically; they must land on the right specimen, coded and flagged, and wait for validation.

## Trigger

An HL7 result message from a @actor:lab-analyzer, received by the integration engine.

## Main flow

1. The result is matched to its specimen and test by barcode.
2. It is stored as awaiting validation, with LOINC code, unit, reference range and flags.

## Edge cases

- Unknown barcode: the result is held for the @actor:lab-technician and never attached to a patient by guess.
- The same message delivered twice creates one result.
- A new value for a result already awaiting validation replaces it; for a released result, it is held for the @actor:lab-technician to decide whether to correct.

## Scenarios

### Scenario: result arrives

- **GIVEN** a received specimen with a potassium test
- **WHEN** the @actor:lab-analyzer sends 4.2 mmol/L
- **THEN** a potassium result of 4.2 awaits validation

### Scenario: unknown barcode

- **GIVEN** a message with a barcode no specimen has
- **WHEN** it arrives
- **THEN** it is held for the @actor:lab-technician and attached to no patient

### Scenario: duplicate message

- **GIVEN** a result already stored
- **WHEN** the same message arrives again
- **THEN** no second result is created
