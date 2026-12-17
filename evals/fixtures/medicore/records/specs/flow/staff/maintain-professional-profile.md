title: Maintain a professional profile
description: The credentialing officer maintains each staff member's profession, specialties, registration numbers, sites and languages.
components: hospital-backend staff-web
initiated-by: credentialing-officer
---
## Purpose

Every module needs to know what a staff member is professionally. The @actor:credentialing-officer keeps it right, for every profession.

## Main flow

1. The @actor:credentialing-officer opens a staff member brought in by the ERP sync.
2. They record profession, specialties, Superintendencia registration numbers, sites and languages.
3. Changes are audited with who and when.

## Errors facing the actor

- A specialty without its registration number: "Enter the registration number for <specialty>". Nothing is saved.

## Scenarios

### Scenario: profile completed

- **GIVEN** a new physician from the ERP
- **WHEN** the @actor:credentialing-officer records internal medicine with its registration number
- **THEN** the profile shows it and credentials can be verified

### Scenario: missing number

- **GIVEN** a specialty without registration number
- **WHEN** it is saved
- **THEN** the message "Enter the registration number for <specialty>" is shown
