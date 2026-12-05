---
title: Back up the database
description: The database is backed up every night and each backup is test-restored.
status: accepted
components: [platform]
initiated-by: [scheduler]
body-hash: 22bfe738d714e123eeeb110c99097179e4282c3435f33bdcf767669b144a80de
---

## Purpose

Every night the platform has a fresh, restorable copy of its database, so data lost to a bad
migration, a deletion or corruption can be recovered.

## Trigger

@actor:scheduler starts the backup job every night at 02:00 UTC.

## Main flow

1. The job takes a full base backup from the synchronous standby, not the primary.
2. It encrypts the backup and writes it to object storage in another region, with a retention lock
   of 30 days.
3. It verifies the stored backup's checksums.
4. It restores the backup, with the archived write-ahead log up to the backup's end, into a scratch
   instance.
5. It checks that the scratch instance starts and that the row counts of `orders.orders` and
   `payments.payments` are within 1% of the primary's at backup time.
6. It records the backup as `verified` with its size, duration and restore time, and destroys the
   scratch instance.
7. Every Monday, the drill restores the latest verified backup into an isolated environment and runs
   the application smoke test against it.

## Edge cases

- A backup still running at 05:00 is cancelled and alerted; it never overlaps the next night's.
- If the standby is unavailable, the backup is taken from the primary with I/O limited to 50 MB/s.
- Backups older than 30 days are removed by the storage lifecycle rule, not by the job.

## Scenarios

### Scenario: nightly backup verified

- **GIVEN** a healthy standby
- **WHEN** the 02:00 backup runs
- **THEN** a backup is stored in the other region and marked `verified` after its test restore

### Scenario: restore check fails

- **GIVEN** a backup whose scratch restore does not start
- **WHEN** the check runs
- **THEN** the backup is marked `failed` and the on-call engineer is paged

### Scenario: retention

- **GIVEN** backups from the last 45 nights
- **WHEN** the storage lifecycle rule runs
- **THEN** only the backups of the last 30 days remain
