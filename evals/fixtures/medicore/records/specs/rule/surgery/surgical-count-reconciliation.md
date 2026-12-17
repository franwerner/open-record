title: Surgical count reconciliation
description: Sponge, needle and instrument counts must match before closure is complete; a mismatch requires recount, search and intraoperative X-ray, then a documented exception signed by surgeon and circulating nurse, which opens a patient safety incident.
components: hospital-backend
---
## Purpose

Retained surgical items are a never-event. Counts must reconcile or the exception must be explicit.

## Rule

- Counts of sponges, needles and instruments are recorded at the start, before closure of a cavity, and at skin closure.
- The final count must match the initial count plus items added, before sign-out.
- On mismatch: recount; search; intraoperative X-ray. If still unresolved, a documented exception signed by the @actor:surgeon and the circulating @actor:nurse allows sign-out, and a patient safety incident is opened automatically.

## Scenarios

### Scenario: counts match

- **GIVEN** 20 sponges at start and 5 added
- **WHEN** 25 are counted at closure
- **THEN** sign-out can proceed

### Scenario: mismatch blocks

- **GIVEN** a final count one sponge short
- **WHEN** sign-out is attempted
- **THEN** it is refused until the mismatch is resolved or an exception is signed

### Scenario: exception

- **GIVEN** a mismatch after recount, search and a negative X-ray
- **WHEN** the @actor:surgeon and the circulating @actor:nurse sign the exception
- **THEN** sign-out can proceed and a patient safety incident is opened
