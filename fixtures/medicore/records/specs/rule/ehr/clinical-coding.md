title: Clinical coding standards
description: Problems are coded in SNOMED CT (international edition with Spanish descriptions) and diagnoses in ICD-10 (MINSAL version), using only codes from the loaded releases.
components: hospital-backend
---
## Purpose

Coded problems and diagnoses can be reported, billed and exchanged; free text cannot.

## Rule

- Problems are coded in SNOMED CT, international edition with Spanish descriptions, until the Chilean extension is published and loaded.
- Diagnoses are coded in ICD-10, MINSAL version.
- Only codes present in the currently loaded release can be chosen. A code retired in a later release stays on existing entries and is shown as retired.

## Scenarios

### Scenario: SNOMED problem

- **GIVEN** the loaded SNOMED CT release
- **WHEN** a @actor:physician adds a problem
- **THEN** they choose a SNOMED CT concept, shown with its Spanish description

### Scenario: ICD-10 diagnosis

- **GIVEN** the loaded ICD-10 MINSAL release
- **WHEN** a @actor:physician records a diagnosis
- **THEN** they choose an ICD-10 code from it

### Scenario: code not in release

- **GIVEN** a code absent from the loaded release
- **WHEN** a @actor:physician tries to use it
- **THEN** it is not offered

### Scenario: retired code kept

- **GIVEN** a problem coded with a concept retired in the newly loaded release
- **WHEN** the problem list is opened
- **THEN** the problem keeps its code, marked retired
