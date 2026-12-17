title: Estimate an elective cost
description: A billing clerk prepares a presupuesto for elective care from the procedure catalogue, expected stay and payer, showing insurer coverage and the patient's part.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Patients deciding on elective care need to know what they will pay; the deposit is based on it. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk chooses the procedures from the catalogue, the expected stay and bed type, and the patient's payer.
2. The estimate is priced per tariff-selection: total, insurer coverage, and the patient's part.
3. It is given to the patient, valid for 30 days, and its patient part sets the elective deposit.

## Scenarios

### Scenario: ISAPRE estimate

- **GIVEN** an elective cholecystectomy for an ISAPRE patient
- **WHEN** the @actor:billing-clerk prepares the estimate
- **THEN** it shows total, ISAPRE coverage and the copayment

### Scenario: self-pay

- **GIVEN** a self-pay patient
- **WHEN** the estimate is prepared
- **THEN** the patient part is the whole amount
