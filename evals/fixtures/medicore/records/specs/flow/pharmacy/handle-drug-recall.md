title: Handle a drug recall
description: A pharmacist quarantines a recalled lot in every location and lists the patients who received it.
components: hospital-backend staff-web
initiated-by: pharmacist
---
## Purpose

A recalled lot must leave circulation everywhere at once, and the patients exposed must be known. Done by the @actor:pharmacist.

## Main flow

1. The @actor:pharmacist enters the recalled drug and lot, with the recall reference.
2. The lot is quarantined in every pharmacy and ward stock location; it can no longer be dispensed or withdrawn.
3. The patients who received the lot, and when, are listed.

## Scenarios

### Scenario: quarantined everywhere

- **GIVEN** lot L123 in two pharmacies and one ICU
- **WHEN** the @actor:pharmacist recalls it
- **THEN** it is quarantined in all three

### Scenario: exposed patients

- **GIVEN** lot L123 dispensed to 12 patients
- **WHEN** it is recalled
- **THEN** the 12 patients are listed with dates
