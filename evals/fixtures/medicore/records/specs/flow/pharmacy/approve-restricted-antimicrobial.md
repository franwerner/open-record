title: Approve a restricted antimicrobial
description: An infectious-disease physician approves or declines a carbapenem, vancomycin, linezolid or colistin order within 48 hours.
components: hospital-backend staff-web
initiated-by: physician
---
## Purpose

Restricted antimicrobials need specialist approval to limit resistance. The approver is an infectious-disease @actor:physician.

## Main flow

1. The infectious-disease @actor:physician opens the list of restricted antimicrobial orders awaiting approval.
2. They approve, or decline with a recommendation; the prescriber is notified.

## Branches

- **[2] declined**: the @actor:pharmacist is prompted to put the order on hold.

## Scenarios

### Scenario: approved

- **GIVEN** a vancomycin order started 20 hours ago
- **WHEN** the infectious-disease @actor:physician approves it
- **THEN** it stays active and no 48-hour hold applies

### Scenario: declined

- **GIVEN** a meropenem order
- **WHEN** it is declined with a recommendation
- **THEN** the prescriber is notified and the @actor:pharmacist is prompted to hold it
