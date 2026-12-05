---
title: Structured logs carry trace ids
description: Every log line is JSON and carries the trace id of the request or job that produced it.
status: accepted
body-hash: 1f01dd433b98e6dd280d45614f01a26ef57cfa2d07d7309667229955bc3ff137
---

## Context

One action crosses several processes: a request places an order, the outbox relay publishes
`order.placed`, a worker sends the confirmation, another delivers webhooks. When something goes
wrong, the on-call engineer has to follow that action across web processes, relay and workers,
about 2 GB of logs a day. Free-text log lines cannot be filtered reliably, and without a shared
identifier there is no way to tie a failed webhook to the request that caused it.

## Decision

Every log line is JSON and carries the trace id of the request or job that produced it.

- Each line has at least `ts` (RFC 3339, UTC, milliseconds), `level`, `msg`, `trace_id`,
  `span_id`, `module` and `process` (`web`, `worker`, `relay`); other fields are named keys,
  never interpolated into `msg`.
- A request gets its trace id from an incoming W3C `traceparent` header, or a new one at the
  gateway; the id is returned to the caller in the `Trace-Id` response header.
- A job and an outbox event store the trace id of the transaction that created them, and the
  worker that handles them continues that trace, so one id links a request to every email and
  webhook it caused.
- Levels: `error` for a failure someone must look at, `warn` for a handled anomaly, `info` for a
  business event, `debug` disabled in production.
- Logs are shipped to the central log store and kept 30 days; traces are sampled at 10%, and at
  100% for requests that fail.
- Every log line passes through the redaction step before it is written
  (`decisions/platform/observability/redact-personal-data-in-logs.md`).

## Alternatives

- **Plain text logs.** Rejected: searches by field would depend on regular expressions that break
  when a message changes.
- **Request ids without propagation to jobs.** Rejected: the asynchronous half of every action
  would be invisible.
- **Traces only, no logs.** Rejected: sampled traces miss rare failures that a log line keeps.

## Consequences

- Log statements are written with fields, which code review checks.
- `Trace-Id` lets @actor:support-agent hand engineers one id for a reported problem.
