title: Perform an independent double check
description: For a high-alert dose, a second nurse independently checks patient, drug, dose, route and rate and signs with their own PIN on the same device.
components: medication-administration nurse-mobile
initiated-by: nurse
---
## Purpose

High-alert medications need two people who check independently, not one who watches the other.

## Main flow

1. The first @actor:nurse has scanned wristband and drug for a high-alert dose.
2. A second @actor:nurse checks patient, drug, dose, route and, for infusions, rate and pump setting, independently.
3. The second @actor:nurse re-authenticates with their own PIN on the same device; both identities are stored with the dose.

## Errors facing the actor

- Same person as first nurse: "A different nurse must perform the double check". Nothing is signed.

## Scenarios

### Scenario: insulin checked

- **GIVEN** a scanned insulin dose
- **WHEN** a second @actor:nurse checks it and signs with their PIN
- **THEN** the dose can be recorded with both identities

### Scenario: self check

- **GIVEN** a scanned heparin dose
- **WHEN** the same @actor:nurse tries to sign as second checker
- **THEN** the message "A different nurse must perform the double check" is shown
