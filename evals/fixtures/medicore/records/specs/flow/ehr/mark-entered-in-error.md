title: Mark an entry entered-in-error
description: The author of a note, problem, diagnosis, allergy or document, or the him-officer, marks it entered-in-error with a reason; it stays readable struck through.
components: hospital-backend staff-web
initiated-by: physician resident-physician nurse pharmacist him-officer
---
## Purpose

Entries on the wrong patient or made by mistake must stop counting without disappearing. The author (@actor:physician, @actor:resident-physician, @actor:nurse or @actor:pharmacist) or the @actor:him-officer does it.

## Main flow

1. The author of a note, problem, diagnosis, allergy or document, or the @actor:him-officer, marks it entered-in-error with a reason.
2. The entry is shown struck through with the reason, who marked it and when; it no longer counts for checks, lists or the portal.

## Errors facing the actor

- No reason: "Give a reason". Nothing changes.
- Not the author and not the @actor:him-officer: the action is not offered.

## Scenarios

### Scenario: wrong patient

- **GIVEN** a nursing note written on the wrong patient by a @actor:nurse
- **WHEN** that @actor:nurse marks it entered-in-error with reason "wrong patient"
- **THEN** it shows struck through with the reason and is hidden from the portal

### Scenario: him-officer marks

- **GIVEN** a document scanned to the wrong patient by a receptionist
- **WHEN** the @actor:him-officer marks it entered-in-error with a reason
- **THEN** it shows struck through

### Scenario: not the author

- **GIVEN** a problem added by another @actor:physician
- **WHEN** a @actor:resident-physician looks for the action
- **THEN** none is offered
