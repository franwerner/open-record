title: Public waiting-room screen shows no names
description: The public waiting-room screen shows only ticket number, ESI colour and status.
components: hospital-backend staff-web
---
## Purpose

Waiting patients want to know where they stand; nobody else in the waiting room may learn who is there.

## Rule

- Each ED visit gets a ticket number at arrival.
- The public waiting-room screen shows only ticket number, ESI colour and status for each waiting patient.
- It never shows names, MRN, RUT, age, sex, chief complaint or diagnosis.

## Scenarios

### Scenario: screen content

- **GIVEN** a waiting ESI 4 patient with ticket 042
- **WHEN** the public screen shows them
- **THEN** it shows "042", the ESI 4 colour and their status, and nothing else

### Scenario: unidentified patient

- **GIVEN** an unidentified patient named "Unknown Male H1-0003"
- **WHEN** the public screen shows them
- **THEN** only their ticket number, ESI colour and status are shown
