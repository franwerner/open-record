---
title: Migrations are backward compatible
description: Every schema migration works with the previous release, so a deploy can be rolled back without undoing it.
status: accepted
depends-on: [decisions/platform/delivery/blue-green-deploys.md]
body-hash: d3f6421a4c7af63224f1e984ef47699ea3b20b90a0eb3a6731c94efe3206d3f8
---

## Context

With blue-green deployments (`decisions/platform/delivery/blue-green-deploys.md`), the new release
runs its migrations while the old one still serves traffic on the same database, and a rollback
switches traffic back to the old code without touching the schema. A migration that renames a
column, drops a table or adds a required column breaks the old code at that moment. Reverting
migrations under pressure is risky and can lose data written in between.

## Decision

Every schema migration works with the previous release, so a deploy can be rolled back without
undoing it.

- Changes follow expand and contract: add the new column or table, write to both, backfill, read
  from the new one, and remove the old one in a later release, at least one release after the code
  stopped using it.
- A new column is nullable or has a default; a `NOT NULL` constraint is added in a later release,
  after the backfill.
- Renames are done as add, copy and drop, never `ALTER … RENAME` on a live column.
- Indexes are created with `CONCURRENTLY`; migrations run with `lock_timeout` of 5 seconds and fail
  instead of waiting longer for a lock.
- Backfills of more than 10,000 rows run as background jobs in batches, not inside the migration.
- Down migrations are not written; recovery is a new forward migration.
- CI runs the previous release's test suite against the new schema; a failure blocks the merge.

## Alternatives

- **Stop traffic while migrating.** Rejected: downtime on every schema change.
- **Down migrations for rollback.** Rejected: they rarely get tested and can drop data written
  after the deploy.
- **Separate schema and code deploys by hand.** Rejected: relies on people remembering the order.

## Consequences

- Removing or renaming something takes two or three releases instead of one.
- The schema temporarily carries old and new columns side by side.
- Rollback is always a traffic switch, never a database operation.
