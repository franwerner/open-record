title: Regularise a pending bono
description: A billing clerk or cashier issues the bono for a visit checked in as payment pending, within 72 hours, and collects any copayment owed.
components: hospital-backend staff-web
initiated-by: billing-clerk cashier
---
## Purpose

Visits checked in as payment pending must be paid for afterwards. Done by the @actor:billing-clerk or @actor:cashier.

## Main flow

1. The user opens the pending bonos list, oldest first.
2. They issue the bono through the @actor:bono-provider, or record the insurer's authorisation for insurers not on I-Med.
3. Any copayment owed is added to the patient's balance.

## Edge cases

- A pending bono not regularised 72 hours after check-in is flagged to the billing manager.

## Scenarios

### Scenario: regularised

- **GIVEN** a pending bono from yesterday and I-Med back online
- **WHEN** the @actor:billing-clerk issues it
- **THEN** the bono is issued and the copayment is on the patient's balance

### Scenario: overdue

- **GIVEN** a pending bono from 72 hours ago
- **WHEN** the time passes
- **THEN** it is flagged to the billing manager
