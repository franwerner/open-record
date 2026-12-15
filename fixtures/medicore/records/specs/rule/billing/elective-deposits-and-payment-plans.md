title: Elective deposits and payment plans
description: For elective care only: self-pay patients deposit 100% of the estimate, insured patients the estimated copayment; payment plans with pagaré up to 12 monthly instalments.
components: hospital-backend
---
## Purpose

Elective care can be secured in advance; emergencies never can (no-guarantee-in-emergency).

## Rule

- Before elective admission or surgery: a self-pay patient deposits 100% of the estimate; an insured patient pays the estimated copayment.
- A balance from elective care can be financed by a payment plan backed by a pagaré, up to 12 monthly instalments.
- None of this applies to emergency care.

## Scenarios

### Scenario: self-pay deposit

- **GIVEN** an elective self-pay surgery estimated at CLP 2,000,000
- **WHEN** the deposit is requested
- **THEN** CLP 2,000,000 is required

### Scenario: 13 instalments

- **GIVEN** an elective balance
- **WHEN** a plan of 13 instalments is proposed
- **THEN** it is refused; at most 12
