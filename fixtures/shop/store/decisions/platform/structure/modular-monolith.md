---
title: A modular monolith
description: The platform is one deployable with one module per component, and modules talk only through their public interfaces and events.
status: accepted
body-hash: c70589da5c4976287c157f5fad6021c336b73adc824c45efff7fd65cbfcbe24b
---

## Context

Shopfront is built by about 12 engineers in three teams and serves one store. Its parts are
tightly linked in time: placing an order touches cart, checkout, inventory, payments and orders in
one request. Microservices would turn each of those calls into a network hop with its own failure
modes, deployments and data copies, a cost a team this size cannot carry. A single unstructured
codebase, on the other hand, lets any piece of code reach any table, and boundaries erode within a
year.

## Decision

The platform is one deployable with one module per component: `catalog`, `cart`, `checkout`,
`payments`, `orders`, `inventory`, `accounts`, `notifications` and `platform`.

- Each module exposes a public interface (services and the events it publishes) and keeps
  everything else internal: entities, repositories, adapters.
- A module calls another only through that public interface, or reacts to its events relayed by
  the outbox (`decisions/platform/runtime/transactional-outbox.md`). It never imports another
  module's internals and never reads its tables.
- `platform` holds only technical building blocks (job queue, outbox relay, logging, flags); it
  imports no business module.
- Dependency rules are checked by an architecture test in the build; an import that crosses a
  boundary fails the build, it is not a review comment.
- The same build runs as web processes, job workers and the outbox relay, selected by a start-up
  argument.

## Alternatives

- **Microservices, one per component.** Rejected: nine deployables, distributed transactions for
  checkout and an operations load beyond three teams.
- **A layered monolith without module boundaries.** Rejected: nothing would stop a checkout query
  from joining the orders tables, and the code would be hard to split later.
- **Separate deployables sharing a library.** Rejected: all the deployment cost of services with
  none of the isolation.

## Consequences

- One release ships every module together; a bad change in one module blocks all releases until
  fixed or flagged off.
- A module could be extracted into a service later, since it already talks through an interface
  and events.
- Scaling is per process role (web, workers, relay), not per module.
