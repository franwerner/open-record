title: Approve a patient's own medication
description: When the pharmacy cannot supply a drug, the pharmacist identifies and approves each of the patient's own medications; nurses then give it like any other dose.
components: medication-administration pharmacy staff-web
initiated-by: pharmacist
---
## Purpose

Patients' own medications are used only when the pharmacy cannot supply the drug, and only once a @actor:pharmacist has identified them.

## Main flow

1. The @actor:pharmacist links the patient's own product to an active order, recording drug, strength, lot and expiry after identifying it.
2. Nurses give it as any dose, scanning or overriding its barcode.

## Errors facing the actor

- Pharmacy can supply the drug: "The pharmacy supplies this drug". It is not approved.
- Expired product: "This product is expired". It is not approved.

## Scenarios

### Scenario: approved

- **GIVEN** a patient's own specialty drug the pharmacy cannot supply
- **WHEN** the @actor:pharmacist identifies and approves it
- **THEN** nurses can give it against the order

### Scenario: pharmacy can supply

- **GIVEN** a patient's own paracetamol
- **WHEN** the @actor:pharmacist tries to approve it
- **THEN** the message "The pharmacy supplies this drug" is shown
