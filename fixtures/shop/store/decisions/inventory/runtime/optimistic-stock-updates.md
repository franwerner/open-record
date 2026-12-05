---
title: Stock updates use optimistic concurrency
description: A stock row carries a version; a conflicting update is retried instead of locking the row.
status: accepted
serves: [specs/rule/no-overselling.md]
body-hash: 6ed85315a565b5686582292a4ada61b4a1cc0044387b57712d14b84083fec3d7
---

## Context

Stock rows are written by checkout reservations, order placement, picking, receiving and the expiry
job, often for the same popular variant at the same moment. During the last sale, about 300 reservations
a minute hit the ten best-selling variants. Locking the row with `SELECT … FOR UPDATE` held locks across
the time checkout spent calling other modules, and requests queued behind each other until they timed
out. Overselling is not acceptable (specs/rule/no-overselling.md), so concurrent updates must still be
serialised correctly.

## Decision

Every row of `stock_summary` and `stock_levels` carries an integer `version`. A stock update reads the
row, computes the new values, and writes them with a conditional update:

`UPDATE … SET held = :new_held, version = version + 1 WHERE variant_id = :id AND version = :read_version
AND on_hand - committed - held >= :quantity`

- If no row is updated because the version changed, the operation re-reads and retries, up to 5 times,
  waiting a random 5 to 50 ms between attempts.
- If no row is updated because the availability condition failed, the operation stops at once with
  `out_of_stock`; retrying would not help.
- After 5 conflicts the request fails with `stock_busy`, which checkout shows as "Please try again".
- The transaction that changes stock does only that, plus its movement and outbox rows: no calls to
  other modules or services happen inside it.
- Conflicts and `stock_busy` answers are counted per variant, and an alert fires when `stock_busy`
  exceeds 1% of reservations over 5 minutes.

## Alternatives

- **Pessimistic row locks.** Rejected: they caused the queueing above, and a slow caller blocks every
  other buyer of the variant.
- **A single-threaded stock service per variant.** Rejected: a new moving part to run and scale for a
  problem the database's conditional update already solves.

## Consequences

- Under heavy contention a few requests fail with `stock_busy` instead of waiting.
- Each stock write must carry the version it read, which every code path that touches stock follows.
- The availability check and the write are one statement, so no interleaving can oversell.
