title: Signed notes are immutable
description: A signed clinical note never changes; corrections and additions are signed addenda, and wrong entries are marked entered-in-error, never deleted.
components: hospital-backend
---
## Purpose

A signed note is a legal record of what a clinician knew and decided at that time.

## Rule

- Once signed, a note's text, author, times and signature never change.
- Corrections and additions are appended as addenda, each signed and timestamped by its own author.
- A note written on the wrong patient or by mistake is marked entered-in-error with a reason; it stays readable as struck through and is never deleted.

## Scenarios

### Scenario: edit refused

- **GIVEN** a signed progress note
- **WHEN** its author tries to edit the text
- **THEN** the edit is refused and an addendum is offered

### Scenario: addendum appended

- **GIVEN** a signed note
- **WHEN** a @actor:physician adds a signed addendum
- **THEN** the original text is unchanged and the addendum shows below it with its own author and time

### Scenario: entered in error stays readable

- **GIVEN** a signed note marked entered-in-error
- **WHEN** anyone opens the timeline
- **THEN** the note shows struck through with the reason
