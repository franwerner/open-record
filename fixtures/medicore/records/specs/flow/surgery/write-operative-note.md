title: Write the operative note
description: The surgeon or resident writes the operative note (procedure performed, findings, complications, blood loss) as a signed EHR note; a resident's needs co-signature.
components: hospital-backend staff-web
initiated-by: surgeon resident-physician
---
## Purpose

The operative note is the surgeon's legal account of the operation. Written by the @actor:surgeon or a surgical @actor:resident-physician.

## Main flow

1. The author opens the case and writes the operative note: procedure performed (from the procedure catalogue, may differ from the planned one), findings, technique, complications, estimated blood loss, implants (pre-filled from the implant register) and specimens.
2. They sign it with PIN re-authentication; it is an EHR note of type operative note on the case's encounter.

## Branches

- **[2] a @actor:resident-physician author**: it awaits co-signature by the attending @actor:surgeon, as resident-co-signature requires.

## Errors facing the actor

- Procedure performed missing: "Choose the procedure performed". Nothing is signed.

## Scenarios

### Scenario: signed

- **GIVEN** a completed knee replacement
- **WHEN** the @actor:surgeon writes and signs the operative note
- **THEN** it is a signed operative note on the encounter, with the implant pre-filled

### Scenario: different procedure

- **GIVEN** a planned laparoscopic cholecystectomy converted to open
- **WHEN** the @actor:surgeon chooses open cholecystectomy as performed
- **THEN** the note records the open procedure

### Scenario: resident

- **GIVEN** a note by a @actor:resident-physician
- **WHEN** they sign it
- **THEN** it awaits the attending @actor:surgeon co-signature
