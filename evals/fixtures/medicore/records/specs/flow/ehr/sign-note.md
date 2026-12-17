title: Sign a note
description: The author signs their draft; it becomes final, or awaits co-signature if the author is a resident.
components: hospital-backend staff-web nurse-mobile
initiated-by: physician resident-physician surgeon nurse pharmacist
---
## Purpose

Signing makes a note part of the legal record, under the author's name. Authors are a @actor:physician, @actor:surgeon, @actor:resident-physician, @actor:nurse or @actor:pharmacist.

## Main flow

1. The author signs their own draft.
2. The note becomes signed with author and time, and `note-signed` is published.

## Branches

- **[1] the author is a @actor:resident-physician**: the note becomes awaiting-co-signature and is routed to the attending @actor:physician.

## Errors facing the actor

- Empty note: "The note is empty". Nothing is signed.
- Someone else's draft: the sign action is not offered.

## Scenarios

### Scenario: signed

- **GIVEN** a draft progress note by a @actor:physician
- **WHEN** they sign it
- **THEN** it is signed and `note-signed` is published

### Scenario: resident signs

- **GIVEN** a draft by a @actor:resident-physician
- **WHEN** they sign it
- **THEN** it is awaiting co-signature and appears in the attending's list

### Scenario: not the author

- **GIVEN** a draft by another @actor:nurse
- **WHEN** a @actor:nurse opens it
- **THEN** no sign action is offered
