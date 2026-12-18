title: Rate limiting at the gateway
description: Rate limiting is applied at the gateway, not in each handler.
---
## Context

Rate limiting needs to see a client's total traffic across every endpoint at once; computed one handler
at a time, it can never see that whole picture.

## Decision

Rate limiting is applied at the gateway, in front of every handler; no handler enforces its own limit.

## Alternatives

Enforcing the limit inside each handler was considered and dropped: it cannot see a client's calls to
any other endpoint, so a client could stay under each handler's own limit while still hammering the
service overall.

## Consequences

A new endpoint never implements its own rate limiting; it relies on the gateway having already applied
one before the request arrives.
