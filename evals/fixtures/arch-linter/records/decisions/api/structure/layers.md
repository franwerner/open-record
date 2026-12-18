title: Layered architecture
description: The domain never imports infrastructure.
---
## Context

The domain logic has to stay testable and portable across infrastructure choices (database driver,
HTTP framework, message broker) without being rewritten every time one of them changes.

## Decision

The domain never imports infrastructure. Infrastructure imports the domain, never the other way
around — dependencies point inward, toward the domain, and never outward from it.

## Alternatives

Letting the domain import a persistence interface defined alongside it was considered, but it blurred
the boundary in practice: once one infrastructure import was allowed, more followed.

## Consequences

Every infrastructure concern needs an adapter in its own package, translating to and from domain types —
more files for a small feature, in exchange for a domain that never has to change when a driver or a
framework is swapped out.
