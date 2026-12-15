title: Record supply consumption
description: At the point of use, a nurse scans a chargeable item against the patient, on nurse-mobile or the OR tablet; supply-consumed is published for billing.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Chargeable supplies are recorded where they are used, so the patient's account is right. Done by the @actor:nurse.

## Main flow

1. The @actor:nurse scans the patient's wristband (or opens the surgical case on the OR tablet) and scans the item.
2. The item is consumed from that sub-stock against the patient's open episode, and `supply-consumed` is published.

## Errors facing the actor

- No open episode: "This patient has no open episode". Nothing is consumed.
- Expired or quarantined lot: "This lot cannot be used". Nothing is consumed.
- Item not chargeable: "This item is issued to the ward; no scan is needed". Nothing is consumed.

## Scenarios

### Scenario: consumed

- **GIVEN** an inpatient and a chargeable central line kit on 3B
- **WHEN** the @actor:nurse scans both
- **THEN** the kit is consumed against the stay and `supply-consumed` is published

### Scenario: quarantined

- **GIVEN** a recalled lot
- **WHEN** it is scanned
- **THEN** the message "This lot cannot be used" is shown
