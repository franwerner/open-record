title: View the bed board
description: The bed manager and ward staff see every bed by site and ward with its state, patient, isolation, expected discharge and cleaning status, plus pending requests, updated live.
components: hospital-backend staff-web
initiated-by: bed-manager nurse
---
## Purpose

The bed board is how the hospital sees its capacity. It is used by the @actor:bed-manager and by ward @actor:nurse staff.

## Main flow

1. The user opens the board for their hospital, optionally filtered by ward.
2. Each bed shows its state, the patient (name, sex, age), isolation, expected discharge date and cleaning status.
3. Pending admission requests are listed by origin (ED, elective, transfer in, ward transfer) with waiting time.
4. The board updates by itself; nobody has to reload it.

## Scenarios

### Scenario: board content

- **GIVEN** an occupied bed whose patient is in contact isolation with expected discharge tomorrow
- **WHEN** the @actor:bed-manager opens the board
- **THEN** the bed shows occupied, the patient, contact isolation and tomorrow's date

### Scenario: pending requests

- **GIVEN** an ED admission request waiting 40 minutes
- **WHEN** the @actor:bed-manager opens the board
- **THEN** the request shows as ED, waiting 40 minutes

### Scenario: live update

- **GIVEN** the board open
- **WHEN** a bed is marked clean
- **THEN** it shows available without a reload
