title: Resolve a surgical count mismatch
description: After recount, search and intraoperative X-ray, an unresolved mismatch is closed by an exception signed by the surgeon and the circulating nurse, which opens a patient safety incident.
components: hospital-backend staff-web
initiated-by: nurse surgeon
---
## Purpose

A count mismatch stops the case until it is resolved or the exception is explicit. Handled by the circulating @actor:nurse and the @actor:surgeon.

## Main flow

1. The @actor:nurse records the recount.
2. If still mismatched, the search and its result are recorded.
3. If still unresolved, an intraoperative X-ray is ordered and its result recorded.
4. If the item is found, counts are corrected and reconciled.

## Branches

- **[4] not found**: the @actor:surgeon and the circulating @actor:nurse sign a documented exception; sign-out can proceed and `count-exception-signed` is published, which opens a patient safety incident automatically.

## Errors facing the actor

- Exception before recount, search and X-ray are recorded: "Record recount, search and X-ray first". Nothing is signed.

## Scenarios

### Scenario: found on recount

- **GIVEN** a sponge mismatch
- **WHEN** the recount finds it
- **THEN** the counts reconcile

### Scenario: exception

- **GIVEN** a needle still missing after search and a negative X-ray
- **WHEN** the @actor:surgeon and the @actor:nurse sign the exception
- **THEN** sign-out can proceed and an incident is opened

### Scenario: exception too early

- **GIVEN** a mismatch with no X-ray recorded
- **WHEN** the exception is signed
- **THEN** the message "Record recount, search and X-ray first" is shown
