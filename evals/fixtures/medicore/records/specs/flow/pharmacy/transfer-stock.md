title: Transfer drug stock between locations
description: A pharmacy technician moves stock between a pharmacy site and ward stock locations; both locations' stock changes.
components: hospital-backend staff-web
initiated-by: pharmacy-technician
---
## Purpose

Stock is tracked per pharmacy site and per ward stock location (ED, ICU, operating rooms). The @actor:pharmacy-technician moves it.

## Main flow

1. The @actor:pharmacy-technician chooses origin and destination and scans each product with lot and quantity.
2. Origin stock decreases and destination stock increases.

## Branches

- **[1] a controlled drug**: the transfer is recorded in the libro de control and the receiving @actor:nurse signs its receipt.

## Errors facing the actor

- More than available at the origin: "Only <n> available". Nothing moves.

## Scenarios

### Scenario: ICU replenished

- **GIVEN** 50 noradrenaline ampoules at the pharmacy
- **WHEN** 20 are transferred to ICU ward stock
- **THEN** the pharmacy has 30 and ICU has 20 more

### Scenario: controlled transfer

- **GIVEN** a morphine transfer to the ED
- **WHEN** it arrives
- **THEN** it is in the libro de control and an ED @actor:nurse signs receipt
