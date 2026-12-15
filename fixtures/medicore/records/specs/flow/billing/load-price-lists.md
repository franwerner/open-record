title: Load price lists
description: The system administrator loads FONASA MLE, ISAPRE, PAD, GRD and private price lists with the billing manager's sign-off; the private list also needs the commercial director's yearly approval.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

Prices are commercial decisions; the @actor:system-administrator loads them once signed off.

## Main flow

1. The @actor:system-administrator loads a price list version with its validity start date: FONASA MLE levels 1 to 3, an ISAPRE agreement, PAD packages, GRD prices, or the private list.
2. They record the billing manager's sign-off; for the private list, also the commercial director's yearly approval.
3. The version applies to services from its start date.

## Errors facing the actor

- No billing manager sign-off: "Record the billing manager sign-off". Nothing is loaded.
- Private list without commercial director approval: "Record the commercial director approval". Nothing is loaded.

## Scenarios

### Scenario: FONASA list

- **GIVEN** a new FONASA MLE list from 1 January signed off
- **WHEN** it is loaded
- **THEN** services from 1 January use it

### Scenario: private list unapproved

- **GIVEN** a private list without commercial director approval
- **WHEN** it is loaded
- **THEN** the message "Record the commercial director approval" is shown
