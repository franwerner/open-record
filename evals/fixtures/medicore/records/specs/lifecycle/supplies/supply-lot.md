title: Supply lot lifecycle
description: A lot is in stock until depleted, expired or quarantined; quarantined and expired lots are returned or destroyed.
components: hospital-backend
---
## Purpose

Expired or recalled supplies must never reach a patient.

## States and transitions

- new → in-stock (receive-supplies)
- in-stock → depleted (the last unit leaves)
- in-stock → expired (its expiry date passes)
- in-stock → quarantined (handle-supply-recall)
- quarantined → returned (sent back to the supplier)
- quarantined → destroyed (destroyed and recorded)
- expired → destroyed (destroyed and recorded)
- expired → returned (sent back to the supplier)

## Scenarios

### Scenario: recalled

- **GIVEN** a lot in stock on 3 wards
- **WHEN** it is recalled
- **THEN** it is quarantined on all 3

### Scenario: expired not consumable

- **GIVEN** an expired lot
- **WHEN** a @actor:nurse scans it at the bedside
- **THEN** consumption is refused
