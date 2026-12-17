title: A tax document for every payment
description: Every payment received produces an electronic tax document (boleta or factura) sent through the DTE provider to the SII; corrections are credit notes.
components: hospital-backend
---
## Purpose

Chilean tax law requires an electronic tax document (DTE) for every sale.

## Rule

- Every payment from a patient produces a boleta electrónica; every amount invoiced to an insurer or company produces a factura electrónica.
- Every DTE is signed and sent to the SII through the @actor:dte-provider; MediCore never holds the signing certificate.
- A DTE is never changed or deleted; it is corrected or voided only by a nota de crédito.

## Scenarios

### Scenario: boleta

- **GIVEN** a copayment paid at the desk
- **WHEN** the @actor:cashier records it
- **THEN** a boleta is issued through the @actor:dte-provider

### Scenario: correction

- **GIVEN** an accepted boleta with a wrong amount
- **WHEN** it is corrected
- **THEN** a nota de crédito is issued and a new boleta follows
