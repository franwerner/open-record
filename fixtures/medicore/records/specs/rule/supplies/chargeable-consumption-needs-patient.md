title: Chargeable consumption needs a patient
description: A chargeable item is consumed only by scanning it against a patient with an open episode at the point of use; non-chargeable items are issued to the ward at replenishment, without per-use recording.
components: supplies billing
---
## Purpose

Chargeable supplies must reach the patient's account; cheap supplies must not cost nursing time.

## Rule

- An item marked chargeable is consumed only by scanning it at the point of use against a patient with an open episode (stay, ED visit, surgical case or outpatient encounter).
- A non-chargeable item is never recorded per use; it is issued to the ward or OR sub-stock at replenishment.

## Scenarios

### Scenario: chargeable without patient

- **GIVEN** a chargeable central line kit
- **WHEN** a @actor:nurse tries to consume it without a patient
- **THEN** it is refused

### Scenario: non-chargeable

- **GIVEN** gloves
- **WHEN** the ward is replenished
- **THEN** they are issued to the ward and never recorded per use
