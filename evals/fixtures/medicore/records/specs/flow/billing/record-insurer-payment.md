title: Record an insurer payment
description: The billing clerk matches an insurer remittance to claims; differences are flagged for follow-up.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Insurers pay in batches; each payment must land on the right claims. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk records a remittance from an @actor:insurer: date, amount, and the claims it pays.
2. Each claim is matched; fully paid claims become paid.
3. Differences between claimed and paid amounts are flagged.

## Scenarios

### Scenario: matched

- **GIVEN** a FONASA remittance covering 30 claims exactly
- **WHEN** it is recorded
- **THEN** the 30 claims are paid

### Scenario: short payment

- **GIVEN** a claim of CLP 500,000 paid CLP 450,000
- **WHEN** the remittance is recorded
- **THEN** the CLP 50,000 difference is flagged
