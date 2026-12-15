title: Write a clinical note
description: Physicians and residents write progress, admission, ED, outpatient and discharge-summary notes; nurses write nursing notes; pharmacists write pharmacotherapy notes; drafts autosave.
components: hospital-backend staff-web nurse-mobile
initiated-by: physician resident-physician surgeon nurse pharmacist
---
## Purpose

Notes are the narrative of care. Each role writes its own kinds of notes.

## Main flow

1. The author opens an open encounter and chooses a note type allowed for their role:
   - @actor:physician and @actor:resident-physician: progress, admission, ED, outpatient consultation, discharge summary;
   - @actor:surgeon and surgical @actor:resident-physician: operative note (see write-operative-note), plus the physician types;
   - @actor:nurse: nursing note;
   - @actor:pharmacist: pharmacotherapy note.
2. They write the note; it autosaves as a draft.
3. The author tags its category, including the sensitive categories mental health, HIV and genetic. A note written in a psychiatry encounter defaults to mental health.

## Errors facing the actor

- Note type not allowed for the role: it is not offered.
- Encounter closed: "Reopen the encounter or add an addendum to a signed note". Nothing is created.

## Scenarios

### Scenario: progress note draft

- **GIVEN** an open inpatient encounter
- **WHEN** a @actor:physician writes a progress note and leaves the page
- **THEN** the draft is saved

### Scenario: nurse note types

- **GIVEN** an open encounter
- **WHEN** a @actor:nurse creates a note
- **THEN** only the nursing note type is offered

### Scenario: closed encounter

- **GIVEN** a closed encounter
- **WHEN** a @actor:pharmacist tries to write a note on it
- **THEN** the message "Reopen the encounter or add an addendum to a signed note" is shown
