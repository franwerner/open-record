title: No guarantee required in emergencies
description: No check, pagaré, deposit or payment may be required as a condition for emergency care, as Ley 19.650 requires; emergency debts follow the Ley de Urgencia rules.
components: billing emergency
---
## Purpose

Chilean law (Ley 19.650) forbids conditioning emergency care on any guarantee. MediCore must make that impossible, not just discouraged.

## Rule

- No check, pagaré, deposit or payment can be requested, recorded as required, or block any step for an ED visit or an emergency surgical case.
- Deposits and pagarés are only possible for elective care.
- Debts from a certified Ley de Urgencia episode follow its rules; FONASA patients can finance the copayment through the FONASA loan.

## Scenarios

### Scenario: ED visit

- **GIVEN** an ED visit
- **WHEN** a @actor:cashier tries to request a deposit for it
- **THEN** the action is not offered

### Scenario: emergency surgery

- **GIVEN** an emergency surgical case
- **WHEN** the case is scheduled
- **THEN** no deposit or estimate is required

### Scenario: elective allowed

- **GIVEN** an elective self-pay surgery
- **WHEN** the @actor:cashier requests the deposit
- **THEN** it is allowed
