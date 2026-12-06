title: Administer an emergency first dose
description: In the ED, ICU or operating rooms, or for a STAT order, the nurse gives the first dose from ward stock before pharmacist verification, recorded as an emergency override.
components: medication-administration pharmacy nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Emergencies cannot wait for verification. verification-before-dispensing allows a first dose from ward stock; MAR records it as such.

## Main flow

1. The @actor:nurse opens an emergency-active order (STAT, or written in the ED, ICU or operating rooms).
2. They withdraw the drug from ward stock and give it with the same scans as administer-dose.
3. The dose is recorded as given under emergency override; the pharmacist must verify the order within 60 minutes.

## Errors facing the actor

- An order outside those conditions: the override is not offered; the dose waits for verification.

## Scenarios

### Scenario: STAT first dose

- **GIVEN** a STAT order not yet verified
- **WHEN** the @actor:nurse gives the first dose from ward stock
- **THEN** it is recorded under emergency override and verification is due in 60 minutes

### Scenario: routine ward order

- **GIVEN** a routine order on a general ward, not verified
- **WHEN** the @actor:nurse looks for the override
- **THEN** it is not offered
