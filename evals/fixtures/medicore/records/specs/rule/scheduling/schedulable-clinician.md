title: Only credentialed clinicians can be scheduled
description: A clinician can only have schedule blocks for a specialty they hold an active credential for.
components: hospital-backend
---
## Purpose

Patients must only be booked with clinicians currently entitled to practise the specialty they are booked for. Credentials are held by the staff module.

## Rule

- A schedule block for a specialty can only be created for a clinician with an active credential for that specialty.
- When a credential stops being active, no new appointments can be booked in that clinician's blocks for that specialty.

## Scenarios

### Scenario: credentialed clinician scheduled

- **GIVEN** a clinician with an active cardiology credential
- **WHEN** the @actor:scheduling-coordinator creates a cardiology block for them
- **THEN** the block is created

### Scenario: uncredentialed clinician refused

- **GIVEN** a clinician without a cardiology credential
- **WHEN** the @actor:scheduling-coordinator creates a cardiology block for them
- **THEN** the block is refused

### Scenario: credential lapses

- **GIVEN** a clinician whose cardiology credential expired yesterday, with open cardiology slots next week
- **WHEN** a @actor:receptionist tries to book one of those slots
- **THEN** the booking is refused
