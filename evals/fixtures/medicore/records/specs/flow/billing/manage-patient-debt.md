title: Manage patient debt
description: The billing clerk sends statements, sets up payment plans with pagaré for elective care (up to 12 instalments), and proposes write-offs for approval.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Patient balances are followed up humanely and within the law. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk opens patients with outstanding balances and sends statements.
2. For elective care, they can set up a payment plan of up to 12 monthly instalments backed by a signed pagaré.
3. For balances that will not be paid, they propose a write-off, approved as write-off-authority requires.

## Errors facing the actor

- Payment plan on an emergency balance: not offered; emergency debts follow the Ley de Urgencia rules.

## Scenarios

### Scenario: payment plan

- **GIVEN** an elective balance of CLP 1,200,000
- **WHEN** the @actor:billing-clerk sets up 12 monthly instalments with a signed pagaré
- **THEN** the account is in a payment plan

### Scenario: write-off proposed

- **GIVEN** a CLP 700,000 balance unpaid for a year
- **WHEN** the @actor:billing-clerk proposes a write-off
- **THEN** it waits for the finance director
