title: Correct a charge
description: The billing clerk reverses or adjusts a charge with a reason; once a tax document exists, the correction is issued as a credit note.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Wrong charges must be fixed visibly, and tax documents only through credit notes. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk opens a charge and reverses or adjusts it, with a reason.
2. The account is recomputed.

## Branches

- **[2] the charge is on an accepted tax document**: a nota de crédito is issued through the @actor:dte-provider, and a new document follows where needed.

## Errors facing the actor

- No reason: "Give a reason". Nothing changes.

## Scenarios

### Scenario: before billing

- **GIVEN** a duplicated charge on an account under review
- **WHEN** the @actor:billing-clerk reverses it with a reason
- **THEN** it is reversed and the account recomputed

### Scenario: after boleta

- **GIVEN** a charge on an accepted boleta
- **WHEN** it is reversed
- **THEN** a credit note is issued
