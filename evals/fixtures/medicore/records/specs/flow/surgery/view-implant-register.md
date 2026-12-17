title: View a patient's implant register
description: Clinicians see every implant a patient received, with UDI, lot, serial, date and case; recalls list the patients with an affected implant.
components: hospital-backend staff-web
initiated-by: physician surgeon nurse
---
## Purpose

Implant traceability protects patients when a device is recalled and informs future care (for example MRI safety). Used by the @actor:physician, @actor:surgeon and @actor:nurse.

## Main flow

1. The user opens a patient's implant register.
2. Each implant shows device, UDI, lot, serial, implant date, case and @actor:surgeon.

## Branches

- **[1] a recall search**: given a device and lot, every patient with that implant is listed.

## Scenarios

### Scenario: register

- **GIVEN** a patient with a knee prosthesis implanted last year
- **WHEN** a @actor:physician opens the register
- **THEN** the prosthesis shows with UDI, lot, serial, date and case

### Scenario: recall search

- **GIVEN** 3 patients with lot X of a device
- **WHEN** a recall search for lot X is run
- **THEN** the 3 patients are listed
