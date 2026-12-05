---
title: Background jobs run from a queue
description: Slow or retryable work runs as jobs from a database-backed queue, never inside a request.
status: accepted
body-hash: b9050f71368af3363092fffafb8f7e5e38b05a098d39f91acf42ab9a40f6d9f6
---

## Context

Much of Shopfront's work is slow or can fail transiently: sending emails and webhooks, capturing
payments, rebuilding search documents, importing CSV files, purging old data. Done inside a
request, it adds seconds of latency and is lost when the process restarts. The platform already
runs PostgreSQL (`decisions/platform/data/one-postgres-database.md`), and the job volume is about
100,000 jobs a day, with peaks of 50 per second.

## Decision

Slow or retryable work runs as jobs from a database-backed queue, never inside a request.

- Jobs live in the `platform.jobs` table: type, payload as JSON, queue name, attempt count,
  `run_at`, status and last error.
- A job is enqueued in the same transaction as the change that causes it, so it exists if and only
  if the change committed.
- Worker processes claim due jobs with `SELECT … FOR UPDATE SKIP LOCKED`, in batches of 10, and
  each queue (`default`, `notifications`, `webhooks`, `payments`, `maintenance`) has its own worker
  count.
- A failed job is retried with exponential backoff, by default up to 5 attempts from 30 seconds to
  30 minutes; a job type may declare its own schedule. After the last attempt the job becomes
  `dead` and raises an alert.
- Jobs must be idempotent: each carries a key, and running it twice has the effect of running it
  once.
- Recurring work is a job enqueued by @actor:scheduler, whose cron entries live in code.
- Finished jobs are deleted after 7 days; dead jobs are kept 30 days for inspection.

## Alternatives

- **A separate broker (RabbitMQ, SQS).** Rejected: a second system to run, and enqueueing would
  no longer be transactional with the change.
- **Redis-backed queue.** Rejected: Redis holds only what can be lost
  (`decisions/platform/runtime/redis-for-caching.md`); jobs cannot be.
- **Threads in the web process.** Rejected: lost on every deploy.

## Consequences

- Queue throughput is bounded by the database; at 50 jobs per second it is a small fraction of
  its capacity, and moving to a broker would be a contained change behind the queue interface.
- Every job handler must be written to be safe to run twice.
