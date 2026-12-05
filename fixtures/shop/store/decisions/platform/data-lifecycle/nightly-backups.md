---
title: Nightly backups kept 30 days
description: The database is backed up nightly, backups are kept 30 days, and one is restored weekly to prove it works.
status: accepted
serves: [specs/process/back-up-the-database.md]
body-hash: 29ddabe21750e3acee1a19191b644cb1f634a59d5e9c507a68cb37a8bcaf777b
---

## Context

All of Shopfront's durable data is in one PostgreSQL database
(`decisions/platform/data/one-postgres-database.md`): orders kept seven years, payments, stock and
accounts. The synchronous standby protects against losing a machine, but not against a bad
migration, a deleted table or corrupted data, which the standby copies at once. Untested backups
are a known failure: the first restore usually happens during the incident that needs it.

## Decision

The database is backed up nightly, backups are kept 30 days, and one is restored weekly to prove it
works.

- @actor:scheduler starts a full base backup every night at 02:00 UTC, taken from the standby so
  the primary carries no load; write-ahead log is archived continuously, which allows recovery to
  any point in the last 30 days.
- Backups are encrypted, written to object storage in another region, and kept 30 days; the
  storage bucket refuses deletion before that age, even by administrators.
- Each nightly backup is checked as soon as it finishes: its checksums are verified and it is
  restored into a scratch instance that must start and answer a row-count query
  (`specs/process/back-up-the-database.md`).
- Every Monday, the latest backup is restored in full into an isolated environment, the
  application's smoke test runs against it, and the restore time is recorded. The target is under
  2 hours for a full restore.
- A failed backup, check or weekly drill pages the on-call engineer.
- The restore procedure is a runbook exercised by an engineer by hand once a quarter.

## Alternatives

- **Rely on the standby only.** Rejected: it replicates mistakes as fast as it replicates data.
- **Keep backups 1 year.** Rejected: older backups hold personal data that accounts deleted since
  then, beyond what retention rules allow, and point-in-time needs are always recent.
- **Back up without restore tests.** Rejected: an unrestorable backup is discovered only when it
  is needed.

## Consequences

- Up to 30 days of history can be recovered; anything older cannot.
- An account anonymised today remains in backups until they expire, at most 30 days.
- Storage for 30 days of backups and WAL costs about 3 times the database size.
