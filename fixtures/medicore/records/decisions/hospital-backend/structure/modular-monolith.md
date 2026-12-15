title: Modular monolith with one module per domain
description: The backend is one Spring Boot deployable with one module per domain under modules/; a module is split out only when it needs to be.
---
## Context

MediCore covers about twenty domains and is built by 25 developers in 4 squads. Many clinical operations touch several domains at once.

## Decision

The backend is a single deployable, with one module per domain under `modules/`. Modules are separated by their boundaries inside the codebase and by their own database schema, not by the network. Transactions stay local inside the one deployable. A module is split into its own service later only if that module needs it. The integration engine is the one exception from the start; see the integration component's structure decisions.

What it forbids: a module reaching into another module's internals or another module's schema; new deployables for a domain without a recorded decision to split it.

## Alternatives

- **One service per domain (microservices).** Rejected: 4 squads cannot run 20 services, and splitting would turn local transactions into distributed ones.

## Consequences

- Module boundaries have to be enforced by tooling and review, because the runtime will not enforce them. The tool is not yet chosen.
- Splitting a module out later stays possible because modules only talk through events and published interfaces, and own their schema.
- Verification: dependency rules between modules checked pre-merge, plus review for what a rule cannot express.
