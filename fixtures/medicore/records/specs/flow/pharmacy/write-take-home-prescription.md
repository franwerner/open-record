title: Write a take-home prescription
description: The prescriber writes a discharge or outpatient prescription, printed with a QR code and signed with the simple e-signature; a receta cheque stays on the official paper form with its folio recorded.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Patients take prescriptions home to our pharmacies or any outside pharmacy. The national electronic prescription service is a later phase. Written by the @actor:physician or @actor:resident-physician.

## Main flow

1. The prescriber writes drug, dose, frequency, duration and quantity; safety checks run as for inpatient orders.
2. They sign with PIN re-authentication; the prescription is printed with a QR code identifying it.
3. It can be dispensed at any hospital pharmacy of the network or any outside pharmacy.

## Branches

- **[1] an estupefaciente**: only an attending @actor:physician can prescribe it, on the official receta cheque paper form filled by hand; MediCore records its folio number against the prescription. A @actor:resident-physician cannot.
- **[1] a psicotrópico**: it is also written on a hand-signed receta retenida, which the dispensing pharmacy keeps.
- **[2] validity**: a take-home prescription is valid for 30 days from signing.

## Errors facing the actor

- Receta cheque without folio: "Enter the receta cheque folio". Nothing is saved.

## Scenarios

### Scenario: printed prescription

- **GIVEN** a discharge reconciliation with 3 take-home medications
- **WHEN** the @actor:physician signs the prescription
- **THEN** it prints with a QR code

### Scenario: receta cheque

- **GIVEN** a take-home morphine prescription
- **WHEN** the @actor:physician fills the paper form and enters its folio
- **THEN** the folio is recorded against the prescription

### Scenario: missing folio

- **GIVEN** a take-home estupefaciente
- **WHEN** it is saved without folio
- **THEN** the message "Enter the receta cheque folio" is shown
