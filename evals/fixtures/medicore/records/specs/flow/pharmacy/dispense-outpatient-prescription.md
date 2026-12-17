title: Dispense an outpatient prescription
description: A pharmacist at a hospital pharmacy scans the prescription QR code and dispenses, recording lot and quantity.
components: hospital-backend staff-web
initiated-by: pharmacist
---
## Purpose

Take-home prescriptions can be filled at our hospital pharmacies by the @actor:pharmacist.

## Main flow

1. The @actor:pharmacist scans the prescription QR code; the prescription and its patient are shown.
2. They dispense, scanning each product; lot and quantity are recorded and stock is reduced.
3. The prescription is marked dispensed (fully or partly) and `prescription-dispensed` is published.

## Errors facing the actor

- Prescription already fully dispensed: "Already dispensed on <date> at <site>". Nothing is dispensed.
- Prescription older than 30 days: "This prescription expired on <date>". Nothing is dispensed.
- Estupefaciente without the receta cheque paper form presented: "The receta cheque form is required". Nothing is dispensed.
- Psicotrópico without the hand-signed receta retenida: "The receta retenida is required". Nothing is dispensed; when dispensed, the pharmacy keeps it.

## Scenarios

### Scenario: dispensed

- **GIVEN** a printed take-home prescription
- **WHEN** the @actor:pharmacist scans it and dispenses all items
- **THEN** it is marked dispensed and stock is reduced

### Scenario: second time

- **GIVEN** a fully dispensed prescription
- **WHEN** it is scanned again
- **THEN** the message "Already dispensed on <date> at <site>" is shown
