title: Write-off authority
description: A billing manager can write off up to CLP 500,000 per account; above that the finance director approves.
components: hospital-backend
---
## Purpose

Writing off debt is giving money away; the authority must match the amount.

## Rule

- A write-off up to CLP 500,000 per account is approved by the billing manager (a @actor:billing-clerk role).
- A write-off above CLP 500,000 per account needs the finance director's approval (a role).
- Every write-off records amount, reason and approver.

## Scenarios

### Scenario: within limit

- **GIVEN** a CLP 300,000 balance
- **WHEN** the billing manager writes it off with a reason
- **THEN** it is written off

### Scenario: above limit

- **GIVEN** a CLP 800,000 balance
- **WHEN** the billing manager tries to write it off
- **THEN** it waits for the finance director
