title: Withdraw from ward stock
description: In the ED, ICU and operating rooms, a nurse takes a dose from ward stock, recorded against the patient's order.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

High-acuity areas work from ward stock; every withdrawal is tied to a patient's order so stock and administration reconcile. Done by the @actor:nurse.

## Main flow

1. The @actor:nurse chooses the patient's active or emergency-active order.
2. They scan the product taken from ward stock; lot and quantity are recorded.
3. Ward stock is reduced and the withdrawal is linked to the order.

## Branches

- **[1] a controlled drug**: the movement is also recorded in the libro de control.

## Errors facing the actor

- No matching order: "There is no order for this drug". Nothing is recorded.
- Product does not match the order: "Wrong product for this order". Nothing is recorded.

## Scenarios

### Scenario: withdrawal

- **GIVEN** an ICU patient with an active noradrenaline order
- **WHEN** the @actor:nurse scans a noradrenaline ampoule from ward stock
- **THEN** ward stock is reduced and the withdrawal is linked to the order

### Scenario: no order

- **GIVEN** no order for midazolam
- **WHEN** the @actor:nurse scans midazolam
- **THEN** the message "There is no order for this drug" is shown
