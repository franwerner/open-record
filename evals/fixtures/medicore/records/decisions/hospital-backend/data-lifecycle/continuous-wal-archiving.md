title: Continuous WAL archiving for PostgreSQL backups
description: The PostgreSQL database is backed up with continuous WAL archiving so at most 5 minutes of data can be lost.
serves: specs/quality/core/database-recovery.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The whole backend lives in one PostgreSQL database, and database-recovery commits to an RPO of 5 minutes and an RTO of 1 hour.

## Decision

The database is backed up with base backups plus continuous WAL archiving, so it can be restored to a point within the last 5 minutes. The backup tool, base backup frequency and archive location are not yet decided.

## Alternatives

None recorded.

## Consequences

- A restore is only trusted once a restore drill has proven it; the drill schedule and owner are not yet decided.
- Verification: restore drills against the RPO and RTO in database-recovery.
