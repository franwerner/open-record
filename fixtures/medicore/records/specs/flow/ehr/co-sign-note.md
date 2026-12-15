title: Co-sign a resident's note
description: The attending physician co-signs a resident's note awaiting co-signature.
components: hospital-backend staff-web
initiated-by: physician surgeon
---
## Purpose

The attending @actor:physician, or the attending @actor:surgeon for operative notes, takes responsibility for a @actor:resident-physician's note.

## Main flow

1. The attending @actor:physician opens their list of notes awaiting co-signature.
2. They co-sign a note; it becomes co-signed with co-signer and time, and the "awaiting co-signature" mark disappears.

## Edge cases

- To correct the note, the attending adds an addendum before or after co-signing; the resident's text is never changed.

## Errors facing the actor

- A @actor:resident-physician trying to co-sign: the action is not offered.

## Scenarios

### Scenario: co-signed

- **GIVEN** a resident note awaiting co-signature
- **WHEN** the attending @actor:physician co-signs it
- **THEN** it is co-signed and the mark disappears

### Scenario: resident cannot co-sign

- **GIVEN** a note awaiting co-signature
- **WHEN** another @actor:resident-physician opens it
- **THEN** no co-sign action is offered
