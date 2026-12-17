title: Staff member lifecycle
description: A staff member is active, can be suspended and reinstated, and becomes inactive on termination.
components: hospital-backend
---
## Purpose

Defines whether a person can be rostered and can use MediCore.

## States and transitions

- new → active (sync-staff-from-erp brings a new hire)
- active → suspended (the @actor:credentialing-officer suspends, for example pending a credential investigation)
- suspended → active (reinstated)
- active → inactive (termination from the ERP, or the @actor:system-administrator deactivates urgently)
- suspended → inactive (termination)

## Scenarios

### Scenario: terminated

- **GIVEN** an active staff member
- **WHEN** the ERP file reports their termination
- **THEN** they are inactive and their future shifts are flagged

### Scenario: suspended not rostered

- **GIVEN** a suspended physician
- **WHEN** the @actor:hr-scheduler assigns them a shift
- **THEN** it is refused
