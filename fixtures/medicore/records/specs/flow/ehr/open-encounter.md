title: Open an ad hoc encounter
description: A physician or resident opens an encounter for a contact that has no ED visit, stay or appointment, such as a phone consultation; encounter-opened is published.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Most encounters open automatically. Contacts outside those paths, such as a phone consultation, still need an encounter to document against.

## Main flow

1. The @actor:physician or @actor:resident-physician opens an encounter for a patient, with its type (for example phone consultation) and reason.
2. The encounter is open and `encounter-opened` is published.

## Errors facing the actor

- No type or reason: "Required: <list of missing fields>". Nothing is opened.

## Scenarios

### Scenario: phone consultation

- **GIVEN** a patient calling about a result
- **WHEN** the @actor:physician opens a phone consultation encounter with a reason
- **THEN** an open encounter exists and `encounter-opened` is published

### Scenario: missing reason

- **GIVEN** an ad hoc encounter without reason
- **WHEN** the @actor:resident-physician submits it
- **THEN** the message "Required: reason" is shown
