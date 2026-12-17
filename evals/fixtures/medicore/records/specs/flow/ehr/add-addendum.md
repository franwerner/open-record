title: Add an addendum
description: A clinician appends a signed addendum to a signed note; the original never changes.
components: hospital-backend staff-web
initiated-by: physician resident-physician nurse pharmacist
---
## Purpose

Signed notes never change; addenda are how they are corrected or completed. Written by a @actor:physician, @actor:resident-physician, @actor:nurse or @actor:pharmacist.

## Main flow

1. The clinician opens a signed note and writes an addendum.
2. They sign it; it is appended below the note with its own author and time.

## Branches

- **[2] the clinician is a @actor:resident-physician**: the addendum awaits co-signature like a note.

## Errors facing the actor

- Note not signed: the addendum action is not offered; drafts are edited directly.

## Scenarios

### Scenario: addendum added

- **GIVEN** a signed discharge summary
- **WHEN** its @actor:physician adds an addendum correcting the follow-up date
- **THEN** the summary is unchanged and the signed addendum shows below it

### Scenario: draft

- **GIVEN** a draft note
- **WHEN** its author looks for the addendum action
- **THEN** none is offered
