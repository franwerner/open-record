title: Scheduled jobs with @Scheduled and ShedLock
description: Scheduled jobs use Spring @Scheduled guarded by ShedLock so each run executes on exactly one backend instance.
serves: specs/process/patient-registry/verify-pending-national-ids.md specs/process/patient-registry/nightly-registry-sync.md
---
## Context

The backend runs as several instances, and scheduled jobs such as the 15-minute national ID verification and the nightly registry sync must run once per schedule, not once per instance.

## Decision

Scheduled jobs are Spring `@Scheduled` methods guarded by a ShedLock lock in PostgreSQL. A failed run is not retried by the scheduler: it is covered by the job's next scheduled run, as each job's process spec describes.

## Alternatives

- **Quartz in cluster mode.** Rejected: heavier than needed for a handful of jobs.

ShedLock was chosen because it reuses PostgreSQL, which is already there, and MediCore has only a handful of jobs.

## Consequences

- Every job must be safe to rerun and must make progress from where the last successful run stopped.
- Verification: an integration test of a failed run, followed by a successful one.
