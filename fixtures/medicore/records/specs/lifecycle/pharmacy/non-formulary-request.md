title: Non-formulary request lifecycle
description: A non-formulary request is pending until approved (up to 7 days by the pharmacist on duty, longer by the P&T chair) or rejected; an approval expires at the end of its period.
components: hospital-backend
---
## Purpose

Defines when a non-formulary drug can be prescribed for a patient.

## States and transitions

- new → pending (request-non-formulary-drug)
- pending → approved (the @actor:pharmacist on duty approves up to 7 days, or the P&T chair approves a longer period)
- pending → rejected (rejected with a reason)
- approved → expired (the approved period ends)

## Scenarios

### Scenario: approved for 5 days

- **GIVEN** a pending request for 5 days
- **WHEN** the @actor:pharmacist on duty approves it
- **THEN** it is approved until the 5th day ends

### Scenario: longer than 7 days

- **GIVEN** a pending request for 14 days
- **WHEN** the @actor:pharmacist on duty tries to approve it
- **THEN** it stays pending for the P&T chair

### Scenario: expires

- **GIVEN** an approval whose period ended
- **WHEN** the period ends
- **THEN** it is expired
