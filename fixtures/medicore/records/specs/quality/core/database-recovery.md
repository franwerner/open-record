title: Database recovery point and time
description: After a database failure, at most 5 minutes of data is lost (continuous WAL archiving) and service is restored within 1 hour.
components: hospital-backend platform
qualifies: specs/rule/patient-registry/clinical-record-retention.md
---
## Purpose

The single PostgreSQL database holds every module's data. A failure must lose little and be recovered quickly, so the clinical record survives as clinical-record-retention requires.

## Scenarios

### Scenario: recovery point

- **GIVEN** the production database fails at an arbitrary moment
- **WHEN** it is restored from backup and archived WAL
- **THEN** at most the last 5 minutes of committed data are lost
- **MEASURE** time between the last recovered transaction and the failure, in a restore drill
- **VERIFIED-IN** pre-release — restore drill confirmed by a person; schedule and owner not yet decided

### Scenario: recovery time

- **GIVEN** the production database fails
- **WHEN** the restore starts
- **THEN** the backend is serving requests again within 1 hour
- **MEASURE** time from failure declared to service restored, in a restore drill
- **VERIFIED-IN** pre-release — restore drill confirmed by a person; schedule and owner not yet decided
