title: Resident notes need co-signature within 24 hours
description: Every note signed by a resident needs co-signature by an attending within 24 hours; until then it shows as 'awaiting co-signature'.
components: hospital-backend
---
## Purpose

Residents document under supervision; the attending takes responsibility by co-signing.

## Rule

- Every note signed by a @actor:resident-physician needs co-signature by an attending @actor:physician.
- The co-signer is the encounter's responsible attending by default; the resident can pick another attending of the same service.
- Until co-signed, others see the note marked "awaiting co-signature".
- A note not co-signed 24 hours after the resident signed it is flagged to its co-signer.
- A discharge order signed by a @actor:resident-physician takes effect only once the attending has co-signed it.

## Scenarios

### Scenario: awaiting co-signature

- **GIVEN** a progress note signed by a @actor:resident-physician
- **WHEN** a @actor:nurse opens it
- **THEN** it is marked "awaiting co-signature"

### Scenario: co-signed

- **GIVEN** a resident note awaiting co-signature
- **WHEN** the attending @actor:physician co-signs it
- **THEN** the mark is removed and the co-signer and time are shown

### Scenario: overdue

- **GIVEN** a resident note signed 24 hours ago and not co-signed
- **WHEN** the time passes
- **THEN** it is flagged to the attending
