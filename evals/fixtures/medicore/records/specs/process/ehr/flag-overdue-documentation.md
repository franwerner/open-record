title: Flag overdue documentation
description: Drafts unsigned after 24 h, resident notes not co-signed after 24 h, and inpatient principal diagnoses missing 72 h after discharge are flagged.
components: hospital-backend
initiated-by: clock
---
## Purpose

Documentation deadlines are tracked by the system, not by memory. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Each of these, once overdue, is flagged once to the person named:

| Overdue item | Due | Flagged to |
|---|---|---|
| Unsigned draft | 24 hours after creation | its author |
| Resident note awaiting co-signature | 24 hours after the resident signed | the attending @actor:physician |
| Inpatient principal diagnosis | 72 hours after discharge | the responsible @actor:physician |

2. A flag clears when the item is done.

## Edge cases

- An item already flagged is not flagged again.

## Scenarios

### Scenario: unsigned draft

- **GIVEN** a draft created 24 hours ago
- **WHEN** the job runs
- **THEN** its author sees it flagged

### Scenario: missing principal diagnosis

- **GIVEN** a stay discharged 72 hours ago with no principal diagnosis
- **WHEN** the job runs
- **THEN** the responsible @actor:physician sees it flagged

### Scenario: cleared

- **GIVEN** a flagged resident note
- **WHEN** the attending co-signs it
- **THEN** the flag clears
