title: Check coverage and settle at check-in
description: At outpatient check-in, coverage is checked and the bono issued in real time through I-Med, or the copayment or self-pay amount is collected; if I-Med is down or the insurer is not on I-Med, check-in continues as payment pending.
components: billing scheduling staff-web
initiated-by: receptionist cashier
---
## Purpose

Billing's side of check-in: the patient's visit is paid for, or recorded as pending, before they see the clinician. Done by the @actor:receptionist or @actor:cashier at the desk.

## Main flow

1. The payer is identified from the patient's coverage: FONASA (with tramo), an ISAPRE and plan, or self-pay.
2. For FONASA MLE or an ISAPRE on I-Med, coverage is checked and the electronic bono issued in real time through the @actor:bono-provider, at the clinician's tariff level.
3. The patient's copayment, or the full amount for self-pay, is collected as in collect-payment.
4. Billing answers scheduling's check-in call: settled.

## Branches

- **[2] the @actor:bono-provider is down, or the insurer is not on I-Med**: billing answers payment pending; the bono is pending and must be regularised within 72 hours.
- **[2] coverage refused** (for example no active plan): the reason is shown; the visit can continue as self-pay or, for urgent cases, as payment pending.

## Scenarios

### Scenario: FONASA bono

- **GIVEN** a FONASA patient checking in for a level 2 clinician
- **WHEN** the @actor:receptionist checks coverage
- **THEN** a bono at level 2 is issued, the copayment is collected and check-in completes

### Scenario: I-Med down

- **GIVEN** the @actor:bono-provider unreachable
- **WHEN** the patient checks in
- **THEN** check-in completes as payment pending and a pending bono is created

### Scenario: self-pay

- **GIVEN** a self-pay patient
- **WHEN** the @actor:cashier collects the private price
- **THEN** a boleta is issued and check-in completes
