title: Sync staff from the ERP
description: Nightly at 02:30, the ERP's file over SFTP brings new hires, contract changes, terminations and electronic sick leave.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

HR master data lives in the @actor:erp; MediCore keeps its staff in step. Triggered by @actor:clock.

## Trigger

Nightly at 02:30, the ERP file arriving over SFTP.

## Main flow

1. New hires become active staff members, keyed by MediCore's internal id, with their RUT, for the @actor:credentialing-officer to complete.
2. Contract changes update dates and sites; a contract renewal makes a registry re-verification due.
3. Terminations make staff inactive, revoke access and flag future shifts.
4. Electronic sick leave becomes absences; affected shifts are flagged.

## Edge cases

- A record already applied (for example an urgent termination) is matched, not duplicated.
- A failed file is alerted and the next night's file is applied in order.

## Scenarios

### Scenario: new hire

- **GIVEN** a new nurse in the file
- **WHEN** it is processed
- **THEN** an active staff member exists for credentialing

### Scenario: sick leave

- **GIVEN** a sick leave for a physician with shifts this week
- **WHEN** it is processed
- **THEN** those shifts are flagged
