---
title: Blue-green deployments
description: A release starts on an idle copy of the platform and traffic switches over only after it is healthy.
status: accepted
serves: [specs/quality/storefront-availability.md]
body-hash: 15bef31346b468d8ae5626406f11e1125bd89ae46e721e49b848b4b07c0f7e9f
---

## Context

Shopfront releases about 10 times a week, often during the day. An in-place rolling restart mixes
old and new versions for minutes, drops some in-flight requests, and makes rollback a second
deploy that takes as long as the first. The storefront availability target
(`specs/quality/storefront-availability.md`) leaves room for about 43 minutes of downtime a month,
which a few bad deploys would use up.

## Decision

A release starts on an idle copy of the platform and traffic switches over only after it is
healthy.

- There are two identical environments, `blue` and `green`, each with its web processes, workers
  and outbox relay, sharing the database and Redis. One is live; the other is idle.
- A release deploys to the idle environment, runs migrations
  (`decisions/platform/data/backward-compatible-migrations.md`), then must pass health checks and a
  smoke test of browse, add to cart and checkout against the payment sandbox, for 5 minutes.
- The load balancer then switches all traffic at once; in-flight requests on the old side have 30
  seconds to finish.
- Workers and the relay on the old side stop claiming jobs before the new side starts, so a job
  type never runs in two versions at once.
- The old environment stays ready for 2 hours; rollback is switching traffic back, which takes
  under 1 minute.
- If the error rate exceeds 1% or checkout p95 doubles in the first 15 minutes, the switch back is
  automatic.

## Alternatives

- **Rolling restarts.** Rejected: mixed versions during the roll, and rollback is a full redeploy.
- **Canary releases to a percentage of traffic.** Rejected for now: needs per-request routing and
  metrics by version; it may follow later on top of blue-green.
- **Deploy in a maintenance window.** Rejected: customers buy at all hours, in several time zones.

## Consequences

- Two environments cost twice the compute for the web tier; the idle side is scaled down to one
  instance per role outside the 2-hour rollback window.
- Database changes must work with both versions, since both run against the same schema.
