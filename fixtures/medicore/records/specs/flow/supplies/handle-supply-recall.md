title: Handle a supply recall
description: A warehouse clerk quarantines a recalled lot or UDI everywhere; for implants the patient safety officer gets the patient list and each treating surgeon is notified.
components: supplies surgery staff-web
initiated-by: warehouse-clerk
---
## Purpose

A recalled device must leave every shelf, and patients who received it must be known. Handled by the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk enters the recalled item and lot or UDI, with the recall reference.
2. It is quarantined at every location, including consignment and in transit.
3. The patients who received it are listed from consumption records.

## Branches

- **[3] an implant**: the list comes from the implant register; the @actor:patient-safety-officer of each hospital receives its patients, and each patient's treating @actor:surgeon is notified in their inbox.

## Scenarios

### Scenario: quarantined

- **GIVEN** a cannula lot on 5 wards
- **WHEN** it is recalled
- **THEN** it is quarantined on all 5

### Scenario: implant recall

- **GIVEN** a prosthesis lot implanted in 4 patients at 2 hospitals
- **WHEN** it is recalled
- **THEN** each @actor:patient-safety-officer gets their hospital's patients and the 4 treating surgeons are notified
