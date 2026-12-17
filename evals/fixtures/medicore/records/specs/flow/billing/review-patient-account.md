title: Review and bill a patient account
description: The billing clerk reviews an account's charges after the grace period, adds or corrects charges with reasons, and bills it: claims to insurers and the patient balance.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Before anything is billed, a person checks the account. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk opens an account under review: every charge with its clinical source and price.
2. They add manual charges or correct charges, each with a reason.
3. They bill it: claims are drafted per payer, and the patient balance (copayment or self-pay) is computed, net of deposits.

## Branches

- **[1] an inpatient stay under a GRD agreement**: billing waits until GRD coding is done.
- **[1] a Ley de Urgencia episode**: bill-ley-de-urgencia-episode applies.

## Scenarios

### Scenario: billed

- **GIVEN** an account under review with 40 charges
- **WHEN** the @actor:billing-clerk bills it
- **THEN** the ISAPRE claim is drafted and the patient balance computed net of the deposit

### Scenario: waiting for GRD

- **GIVEN** a stay under a GRD agreement not yet coded
- **WHEN** the @actor:billing-clerk tries to bill it
- **THEN** it is refused until GRD coding is done
