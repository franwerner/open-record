title: Request a non-formulary drug
description: A prescriber requests a non-formulary drug for a patient with a justification; the pharmacist on duty approves up to 7 days, longer goes to the P&T chair.
components: hospital-backend staff-web
initiated-by: physician resident-physician pharmacist
---
## Purpose

Sometimes the right drug is not in the formulary. The @actor:physician or @actor:resident-physician asks; the @actor:pharmacist on duty or the P&T chair decides.

## Main flow

1. The prescriber requests the drug for the patient, with justification and requested period.
2. The @actor:pharmacist on duty approves (up to 7 days) or rejects with a reason.
3. While approved, the drug can be prescribed for that patient.

## Branches

- **[2] more than 7 days requested**: the request goes to the P&T chair.

## Errors facing the actor

- No justification: "Give the justification". Nothing is requested.

## Scenarios

### Scenario: approved

- **GIVEN** a request for 5 days
- **WHEN** the @actor:pharmacist on duty approves it
- **THEN** the drug can be prescribed for the patient for 5 days

### Scenario: needs chair

- **GIVEN** a request for 30 days
- **WHEN** it is submitted
- **THEN** it waits for the P&T chair
