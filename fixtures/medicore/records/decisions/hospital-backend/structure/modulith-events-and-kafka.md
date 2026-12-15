title: Spring Modulith events between modules, Kafka for anything leaving the monolith
description: Modules talk through in-process Spring Modulith events with the event publication registry as transactional outbox; Kafka carries only events leaving the monolith.
---
## Context

Modules must not call into each other's internals, and other domains react to things like `patients-merged`. Some consumers live outside the monolith: the integration engine and reporting.

## Decision

- Between modules: in-process Spring Modulith application events. The Spring Modulith event publication registry is the transactional outbox, so an event is recorded in the same transaction as the change that caused it and redelivered if a listener fails.
- Leaving the monolith (integration engine, reporting): Kafka. Events are externalised to Kafka from the same publication registry.
- Modules do not use Kafka to talk to each other.

## Alternatives

- **Kafka between modules too.** Rejected: too much operational load for what are in-process calls.

## Consequences

- Event listeners must be safe to run more than once, since the registry redelivers.
- Kafka is needed in every environment where the integration engine or reporting runs.
- Verification: import and dependency rules between modules pre-merge, plus review.
