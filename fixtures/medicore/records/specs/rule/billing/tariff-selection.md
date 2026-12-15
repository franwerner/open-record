title: Tariff selection
description: A charge is priced from the patient's payer, the applicable agreement or tariff level, and the price list in force on the date of service.
components: hospital-backend
---
## Purpose

The same service has different prices for FONASA (MLE levels 1 to 3), each ISAPRE agreement, PAD packages, GRD agreements and private patients.

## Rule

- Each charge is priced from: the payer on the date of service (FONASA, an ISAPRE, or self-pay), the agreement or modality that applies (MLE tariff level of the clinician, ISAPRE agreement, PAD package, GRD agreement, private list), and the price list version in force on the date of service.
- Amounts are in CLP, or in UF where an ISAPRE plan or private agreement sets them in UF; a UF amount is converted to CLP at the UF value of the date of service.
- A later price list never reprices existing charges.

## Scenarios

### Scenario: FONASA MLE level

- **GIVEN** a FONASA patient seen by a clinician at MLE level 2
- **WHEN** the consultation is charged
- **THEN** the FONASA level 2 tariff applies

### Scenario: date of service

- **GIVEN** a service on 30 December and a new price list from 1 January
- **WHEN** the charge is billed in January
- **THEN** the December price applies

### Scenario: self-pay

- **GIVEN** a self-pay patient
- **WHEN** a lab test is charged
- **THEN** the private price list applies
