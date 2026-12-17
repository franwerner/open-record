title: Clinical note lifecycle
description: A note is a draft until signed; a resident's signed note awaits co-signature; any signed note can be marked entered-in-error.
components: hospital-backend
---
## Purpose

Defines when a note is final and who has vouched for it.

## States and transitions

- new → draft (write-clinical-note)
- draft → signed (sign-note by a @actor:physician, @actor:nurse or @actor:pharmacist author)
- draft → awaiting-co-signature (sign-note by a @actor:resident-physician author)
- awaiting-co-signature → co-signed (co-sign-note by an attending @actor:physician)
- signed → entered-in-error (mark-entered-in-error)
- awaiting-co-signature → entered-in-error (mark-entered-in-error)
- co-signed → entered-in-error (mark-entered-in-error)

## Scenarios

### Scenario: physician signs

- **GIVEN** a draft by a @actor:physician
- **WHEN** they sign it
- **THEN** it is signed

### Scenario: resident signs

- **GIVEN** a draft by a @actor:resident-physician
- **WHEN** they sign it
- **THEN** it is awaiting-co-signature

### Scenario: signed cannot return to draft

- **GIVEN** a signed note
- **WHEN** its author tries to reopen it as a draft
- **THEN** it stays signed
