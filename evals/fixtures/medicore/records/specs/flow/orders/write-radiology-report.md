title: Write a radiology report
description: A radiologist writes and signs the final report in MediCore; a resident's preliminary report needs the radiologist's co-signature within 12 hours.
components: hospital-backend staff-web
initiated-by: radiologist resident-physician
---
## Purpose

Imaging reports live in MediCore with the rest of the record, though images are in the RIS/PACS. Written by the @actor:radiologist, or by a @actor:resident-physician as a preliminary report.

## Main flow

1. The @actor:radiologist opens a performed study from the reporting worklist, with a link to the images in the RIS/PACS.
2. They write the report (findings, impression) and sign it with PIN re-authentication; the order becomes final-reported and `report-final` is published.

## Branches

- **[2] a @actor:resident-physician writes it**: it is signed as preliminary and routed to a @actor:radiologist, who must co-sign or replace it within 12 hours.
- **[2] a critical finding**: the critical result notification starts.
- **[2] after final**: changes are signed addenda.

## Errors facing the actor

- Empty impression: "Write the impression". Nothing is signed.

## Scenarios

### Scenario: final report

- **GIVEN** a performed chest CT
- **WHEN** the @actor:radiologist signs the report
- **THEN** the order is final-reported and `report-final` is published

### Scenario: resident preliminary

- **GIVEN** a performed X-ray
- **WHEN** a @actor:resident-physician signs a preliminary report
- **THEN** it is preliminary and in the @actor:radiologist co-signature list

### Scenario: critical finding

- **GIVEN** a CT with a pulmonary embolism
- **WHEN** the @actor:radiologist marks it critical and signs
- **THEN** the critical result notification starts
