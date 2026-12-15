title: Pay a balance in the portal
description: A patient or caregiver pays an outstanding balance in the portal through Webpay Plus; the payment is applied and a boleta is issued.
components: hospital-backend portal
initiated-by: patient caregiver
---
## Purpose

Patients can settle balances without coming to the desk. Done by the @actor:patient or a @actor:caregiver.

## Main flow

1. The @actor:patient or @actor:caregiver opens their balances in the portal and chooses what to pay.
2. They pay through the @actor:payment-gateway.
3. On confirmation from the @actor:payment-gateway, the payment is applied and a boleta is issued and shown in the portal.

## Branches

- **[2] the payment is declined or abandoned**: nothing is applied and the balance stays.

## Scenarios

### Scenario: paid

- **GIVEN** a CLP 35,000 balance
- **WHEN** the @actor:patient pays it through Webpay Plus and the gateway confirms
- **THEN** the balance is zero and the boleta is in the portal

### Scenario: declined

- **GIVEN** a balance
- **WHEN** the card is declined
- **THEN** the balance is unchanged
