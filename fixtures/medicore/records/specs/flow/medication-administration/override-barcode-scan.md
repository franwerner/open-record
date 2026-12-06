title: Override an unreadable barcode
description: When a wristband or drug barcode cannot be read, the nurse confirms manually with a reason; high-alert drugs also need the double check; overrides are reported.
components: medication-administration nurse-mobile
initiated-by: nurse
---
## Purpose

Barcodes fail. The @actor:nurse must still be able to give the dose, visibly and accountably.

## Main flow

1. The @actor:nurse chooses override for the wristband or the drug scan, with a reason (damaged barcode, no barcode, scanner failure).
2. They confirm the patient or drug manually against the order.
3. The dose continues as in administer-dose; the override is recorded with reason and nurse.

## Branches

- **[2] a high-alert drug**: the second @actor:nurse double check is also required.

## Errors facing the actor

- No reason: "Give a reason for the override". Nothing continues.

## Scenarios

### Scenario: damaged drug barcode

- **GIVEN** a vial with a damaged barcode
- **WHEN** the @actor:nurse overrides with reason "damaged barcode" and confirms the drug
- **THEN** the dose can be recorded and the override is logged

### Scenario: high-alert override

- **GIVEN** an insulin pen with no readable barcode
- **WHEN** the @actor:nurse overrides
- **THEN** a second @actor:nurse double check is required before recording
