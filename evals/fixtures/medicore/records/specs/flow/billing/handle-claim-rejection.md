title: Handle a claim rejection
description: The billing clerk works rejected or partly accepted claims: reads the reasons, corrects and resubmits, or moves the amount to the patient or to write-off.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Rejections are money left on the table until someone acts. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk opens the rejected claims list with the @actor:insurer reasons.
2. They correct the claim (codes, data, documents) and resubmit it; or move the rejected amount to the patient balance when the plan does not cover it; or propose a write-off.

## Branches

- **[1] an insurer without electronic responses**: the @actor:billing-clerk records the response received from the portal.

## Scenarios

### Scenario: resubmitted

- **GIVEN** a claim rejected for a missing document
- **WHEN** the @actor:billing-clerk attaches it and resubmits
- **THEN** the claim is submitted again

### Scenario: to patient

- **GIVEN** a partly accepted claim for an uncovered service
- **WHEN** the @actor:billing-clerk moves the rejected amount to the patient
- **THEN** the patient balance increases by that amount
