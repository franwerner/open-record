---
title: Redis for caching and ephemeral state
description: Redis holds caches and short-lived state only; losing it loses nothing that cannot be rebuilt.
status: accepted
body-hash: 6a0b05211657c46f348c3c35c092dbdc4e3f9ce0eb54b58745bd38fe4960b5df
---

## Context

Some data is read far more than it changes: category pages, product prices, shipping option
tables. Some state is short-lived by nature: rate-limit counters, login attempt counters, carts.
Keeping all of it in PostgreSQL adds load to the one database every module shares and slows the
storefront; a product page is read about 200 times for every change. Redis answers in under a
millisecond, but its persistence is weaker than the database's.

## Decision

Redis holds caches and short-lived state only; losing it loses nothing the platform cannot rebuild
or does without.

- Allowed: read-through caches of catalog data, keyed by version and expiring after 10 minutes;
  rate-limit and failed-login counters; session lookups; carts with their 30-day TTL
  (`decisions/cart/data/carts-in-redis.md`); feature flag snapshots.
- Not allowed: anything an order, a payment, a stock count or a job depends on. Stock reservations,
  jobs, outbox events and orders are always in PostgreSQL.
- Every key has a TTL; a key without one fails the test that scans key patterns at start-up.
- Caches are invalidated by the owning module when it changes the data, and the TTL bounds
  staleness if an invalidation is missed.
- Redis runs as one primary with one replica, with append-only persistence flushed every second,
  so a restart usually loses at most one second of writes.
- If Redis is unreachable, reads fall through to PostgreSQL, rate limits fail open for 5 minutes
  and then fail closed, and cart operations return an error.

## Alternatives

- **Cache in each process's memory.** Rejected: 6 web processes would each hold a different
  version, and invalidation would need a broadcast.
- **No cache, scale PostgreSQL reads with replicas.** Rejected: replica lag shows stale prices
  anyway, at a higher cost.
- **Use Redis as a durable store.** Rejected: its durability guarantees are weaker than the
  database's, and two durable stores double backup and recovery work.

## Consequences

- A full Redis loss empties carts and resets counters; @actor:customer re-adds items, and no order,
  payment or stock is affected.
- Every cached read needs an invalidation path and a TTL.
