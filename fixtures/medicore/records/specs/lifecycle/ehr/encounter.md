title: Encounter lifecycle
description: An encounter is open until closed; a closed encounter can be reopened within 7 days by its author or the him-officer, with a reason.
components: hospital-backend
---
## Purpose

An encounter groups everything documented in one contact with care: an ED visit, an inpatient stay, an outpatient visit or an ad hoc contact.

## States and transitions

- new → open (automatically for an ED visit, an inpatient stay or an outpatient check-in, or open-encounter for an ad hoc contact)
- open → closed (close-encounter, or the inpatient discharge for an inpatient encounter)
- closed → open (reopen-encounter by its author or the @actor:him-officer, within 7 days of closing, with a reason)

## Scenarios

### Scenario: reopened within 7 days

- **GIVEN** an encounter closed 6 days ago
- **WHEN** its author reopens it with a reason
- **THEN** it is open

### Scenario: not after 7 days

- **GIVEN** an encounter closed 8 days ago
- **WHEN** its author tries to reopen it
- **THEN** it stays closed

### Scenario: reason required

- **GIVEN** an encounter closed yesterday
- **WHEN** the @actor:him-officer reopens it without a reason
- **THEN** it stays closed
