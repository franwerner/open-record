title: Authorise and record self-administration
description: A physician authorises a patient to self-administer inhalers or insulin pens; the nurse records each dose the patient reports.
components: medication-administration nurse-mobile staff-web
initiated-by: physician resident-physician nurse
---
## Purpose

In phase 1, self-administration is limited to inhalers and insulin pens, for patients a @actor:physician or @actor:resident-physician authorises.

## Main flow

1. The prescriber authorises self-administration on an inhaler or insulin pen order.
2. When the patient reports a dose, the @actor:nurse records it as given with the reported time, marked "self-administered, reported by patient".

## Errors facing the actor

- Authorisation for another kind of drug: "Self-administration is limited to inhalers and insulin pens". Nothing is authorised.

## Scenarios

### Scenario: inhaler

- **GIVEN** an authorised salbutamol inhaler order
- **WHEN** the patient reports a dose at 15:10 and the @actor:nurse records it
- **THEN** the dose shows given at 15:10, self-administered

### Scenario: other drug

- **GIVEN** an oral tablet order
- **WHEN** the @actor:physician tries to authorise self-administration
- **THEN** the message "Self-administration is limited to inhalers and insulin pens" is shown
