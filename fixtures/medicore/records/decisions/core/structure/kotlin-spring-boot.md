title: Kotlin and Spring Boot on the JVM
description: The backend is written in Kotlin on Spring Boot, for team skills and the JVM healthcare libraries (HAPI FHIR, HAPI HL7).
---
## Context

The backend has to speak HL7 v2 and FHIR, and the team needs to be productive from the start.

## Decision

The backend modules and the integration engine are written in Kotlin on Spring Boot, on the JVM. Minimum versions: Java 21, Kotlin 2.0, Spring Boot 3.3.

## Alternatives

- **Java on Spring Boot.** Rejected in favour of Kotlin for null safety and less boilerplate. Java stays the runtime, so the JVM healthcare libraries (HAPI FHIR, HAPI HL7) are available either way.

The platform choice itself (JVM and Spring Boot) rests on the team's existing skills and on those libraries.

## Consequences

- HAPI FHIR and HAPI HL7 are available directly, without bridging to another runtime.
- Verification: the minimum versions (Java 21, Kotlin 2.0, Spring Boot 3.3) are pinned in the build and checked pre-merge.
