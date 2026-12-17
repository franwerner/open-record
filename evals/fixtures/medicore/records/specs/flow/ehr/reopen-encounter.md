title: Reopen an encounter
description: The encounter's author or the him-officer reopens a closed encounter within 7 days, with a reason.
components: hospital-backend staff-web
initiated-by: physician resident-physician him-officer
---
## Purpose

Documentation sometimes needs completing after closing. Reopening is limited and explained.

## Main flow

1. The author of the encounter (@actor:physician or @actor:resident-physician) or the @actor:him-officer reopens a closed encounter with a reason, within 7 days of closing.
2. The encounter is open, the reopening is audited with the reason, and `encounter-reopened` is published.

## Errors facing the actor

- More than 7 days after closing: "Encounters can only be reopened within 7 days". Nothing changes.
- No reason: "Give a reason for reopening". Nothing changes.
- Not the author and not the @actor:him-officer: the action is not offered.

## Scenarios

### Scenario: reopened by author

- **GIVEN** an encounter closed 2 days ago by a @actor:physician
- **WHEN** that @actor:physician reopens it with a reason
- **THEN** it is open and the reopening is audited

### Scenario: too late

- **GIVEN** an encounter closed 8 days ago
- **WHEN** the @actor:him-officer tries to reopen it
- **THEN** the message "Encounters can only be reopened within 7 days" is shown

### Scenario: another physician

- **GIVEN** an encounter closed by another @actor:physician
- **WHEN** a @actor:physician who is not its author looks for the action
- **THEN** none is offered
