title: Charge traceability
description: Every charge links to the clinical event that produced it; a manual charge needs a reason and its author.
components: hospital-backend
---
## Purpose

Insurers and patients challenge charges. Every charge must be explainable by what happened clinically.

## Rule

- Every automatic charge records the clinical event it came from (encounter, case, result, study, dose, dispensing, supply consumption, bed-day, ED visit).
- A manual charge records its reason and the @actor:billing-clerk who added it.
- A charge whose clinical event is entered-in-error or cancelled is reversed.

## Scenarios

### Scenario: traced

- **GIVEN** a lab charge
- **WHEN** the @actor:billing-clerk opens it
- **THEN** it links to the released result that produced it

### Scenario: manual charge

- **GIVEN** a manual charge without reason
- **WHEN** the @actor:billing-clerk saves it
- **THEN** it is refused until a reason is given

### Scenario: dose in error

- **GIVEN** a charge from an administered dose
- **WHEN** the dose is marked entered-in-error
- **THEN** the charge is reversed
