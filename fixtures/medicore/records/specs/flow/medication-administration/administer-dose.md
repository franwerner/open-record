title: Administer a dose
description: The nurse (or, for pushes in the ED and ICU, the physician) scans wristband and drug, the five rights are checked, and the dose is recorded as given with real time, lot and site.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse physician resident-physician
---
## Purpose

The bedside moment of giving a drug. Usually the @actor:nurse; in the ED and ICU a @actor:physician or @actor:resident-physician who gives a push records it themselves.

## Main flow

1. The user opens the patient and scans the wristband.
2. They scan the drug; barcode-five-rights is checked against the due dose.
3. They record the dose as given, with the real time, the route site where relevant, and the lot scanned. The scheduled dose becomes given and `dose-administered` is published.

## Branches

- **[2] a high-alert drug**: a second @actor:nurse performs the double check before step 3.
- **[2] a controlled drug with part of the dose not given**: the remainder is wasted through waste-controlled-drug.
- **[3] documented more than 4 hours after the real time**: it is flagged "late" for the ward head nurse.

## Errors facing the actor

- Any five-rights mismatch: the mismatch is named ("Wrong patient", "Wrong drug", "Dose differs from the order", "Outside the administration window"). Nothing is recorded.
- No connection: "Not recorded: no connection". Nothing is recorded.

## Scenarios

### Scenario: dose given

- **GIVEN** a due ceftriaxone dose
- **WHEN** the @actor:nurse scans wristband and vial and records it
- **THEN** the dose is given with time and lot and `dose-administered` is published

### Scenario: physician push in ICU

- **GIVEN** an ICU patient with an active order
- **WHEN** a @actor:physician gives a push and records it after scanning
- **THEN** the dose is given and recorded under that @actor:physician

### Scenario: wrong drug

- **GIVEN** a due dose of drug A
- **WHEN** drug B is scanned
- **THEN** the message "Wrong drug" is shown and nothing is recorded
