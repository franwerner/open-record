title: Surgical urgency categories
description: Cases are emergency (in the OR within 1 h), urgent (6 h), priority (72 h) or elective (scheduled).
components: hospital-backend
---
## Purpose

Everyone must agree how soon a case has to happen.

## Rule

| Category | Target from request to patient in the OR |
|---|---|
| Emergency | 1 hour |
| Urgent | 6 hours |
| Priority | 72 hours |
| Elective | scheduled date |

- A case past its target is flagged on the OR board.

## Scenarios

### Scenario: urgent past target

- **GIVEN** an urgent case requested 6 hours ago, not yet in the OR
- **WHEN** the board is shown
- **THEN** the case is flagged past target

### Scenario: emergency within target

- **GIVEN** an emergency case requested 40 minutes ago
- **WHEN** the board is shown
- **THEN** it is not flagged
