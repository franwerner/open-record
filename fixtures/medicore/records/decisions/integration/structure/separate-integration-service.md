title: Integration engine as a separate service
description: HL7 and partner traffic runs in its own Kotlin service, so its release rhythm is independent and a partner outage cannot take down the clinical app.
depends-on: decisions/hospital-backend/structure/modular-monolith.md
---
## Context

HL7 and partner traffic (@actor:lab-analyzer instruments, @actor:pacs, @actor:insurer systems, the @actor:national-health-id registry) has a different release rhythm from the clinical application, and partners fail in ways MediCore cannot control.

## Decision

The integration engine is a separate deployable under `services/integration`, written in Kotlin/Spring Boot like the backend. Each partner is an adapter inside it. It talks to the monolith through Kafka and through the monolith's published interfaces.

## Alternatives

- **HL7 inside the monolith.** Rejected: a partner outage or a burst of traffic could take down the clinical app, and integration changes would be tied to the clinical release.
- **A commercial engine (Mirth, Rhapsody).** Rejected: licensing cost, and the team would need a second skill set.

## Consequences

- The clinical app keeps running when a partner is down.
- Partner adapters can be released without releasing the clinical app.
- One more service to run and monitor.
