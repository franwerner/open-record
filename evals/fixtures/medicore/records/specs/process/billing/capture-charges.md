title: Capture charges
description: Clinical events become priced charges on the patient's account: consultations, surgical procedures and OR time, lab results, imaging studies, drugs (dispensed for outpatients, administered for inpatients and ED), supplies and ED visits.
components: hospital-backend
initiated-by: clock
---
## Purpose

Charges come from what actually happened clinically, without anyone keying them. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

These events from other modules:

| Event | Charge |
|---|---|
| `encounter-closed` (outpatient) | consultation |
| `case-completed` | each surgical procedure at its catalogue FONASA code; OR time from in-room to out-of-room in 15-minute blocks |
| `result-released` | the lab test |
| `study-performed` | the imaging study |
| `prescription-dispensed` | outpatient drugs dispensed |
| `dose-administered` (inpatient and ED) | the drug administered |
| `supply-consumed` | the chargeable supply or implant |
| `ed-visit-closed` | the ED visit, by ESI level |

## Main flow

1. Each event creates a charge on the open account of its episode, linked to the event, priced per tariff-selection.
2. A cancelled or entered-in-error source reverses its charge.

## Edge cases

- The same event delivered twice creates one charge.
- An event arriving after the account is under review is held for the @actor:billing-clerk.
- OR time rounds up: 61 minutes is 5 blocks of 15 minutes.

## Scenarios

### Scenario: lab charge

- **GIVEN** an open account
- **WHEN** a CBC result is released
- **THEN** a CBC charge linked to the result is on the account

### Scenario: OR time

- **GIVEN** a case in room from 08:00 to 09:01
- **WHEN** `case-completed` arrives
- **THEN** OR time is charged as 5 blocks

### Scenario: inpatient drug

- **GIVEN** an inpatient
- **WHEN** `dose-administered` arrives
- **THEN** the dose is charged; dispensing to the cart is not

### Scenario: duplicate

- **GIVEN** a charge from a result
- **WHEN** the same event arrives again
- **THEN** no second charge is created
