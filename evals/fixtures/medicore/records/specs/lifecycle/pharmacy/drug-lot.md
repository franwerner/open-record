title: Drug lot lifecycle
description: A drug lot is in stock until depleted, expired or quarantined by a recall, then returned or destroyed.
components: hospital-backend
---
## Purpose

Tracks each lot so expired or recalled drugs never reach a patient.

## States and transitions

- new → in-stock (receive-drug-stock)
- in-stock → depleted (the last unit leaves stock)
- in-stock → expired (its expiry date passes)
- in-stock → quarantined (handle-drug-recall)
- quarantined → returned (sent back to the supplier)
- quarantined → destroyed (destroyed, recorded with a witness for controlled drugs)
- expired → destroyed (destroyed, recorded with a witness for controlled drugs)
- expired → returned (sent back to the supplier)

## Scenarios

### Scenario: recall

- **GIVEN** a lot in stock in three locations
- **WHEN** it is recalled
- **THEN** it is quarantined in all three and cannot be dispensed

### Scenario: expired not dispensable

- **GIVEN** an expired lot
- **WHEN** a @actor:pharmacy-technician tries to dispense from it
- **THEN** it stays expired and nothing is dispensed
