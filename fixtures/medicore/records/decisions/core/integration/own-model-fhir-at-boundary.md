title: Own domain model inside, FHIR only at the integration boundary
description: Modules use MediCore's own domain model; FHIR and HL7 shapes exist only in the integration engine's adapters.
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

MediCore exchanges data in HL7 v2 and FHIR with labs, PACS, insurers and the national registry. Its modules model clinical work in their own terms.

## Decision

Modules use MediCore's own domain model. FHIR and HL7 resources are produced and consumed only in the integration engine's adapters, which translate to and from the internal model.

## Alternatives

- **A FHIR-shaped internal model.** Not chosen.

## Consequences

- The internal model can follow MediCore's needs; every external format has one translation point.
- Verification: import rules so HAPI FHIR and HAPI HL7 are used only in the integration engine, plus review.
