title: National registry reached only through the integration engine
description: Only the integration engine talks to the national health ID registry; patient-registry sees its own vocabulary, never the registry's format.
serves: specs/flow/patient-registry/register-patient.md specs/process/patient-registry/verify-pending-national-ids.md specs/process/patient-registry/receive-registry-notifications.md specs/process/patient-registry/nightly-registry-sync.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

Patient-registry verifies RUTs with the @actor:national-health-id registry, receives its pushes and pulls its "changes since" feed.

## Decision

- Only the integration engine talks to the @actor:national-health-id registry, through its adapter there.
- Verification at registration is a synchronous call from patient-registry to the integration engine.
- Pushes arrive at the integration engine and are forwarded to patient-registry as internal messages.
- The registry's formats and codes are translated in the adapter; they never reach patient-registry.

## Alternatives

- **Patient-registry calls the registry directly.** Rejected: it would bring a partner's vocabulary and failures into the clinical app, against the reason the integration engine exists.

## Consequences

- When the integration engine is down, registration falls back to the unverified path, exactly as if the registry were down.
- Verification: import rules so no registry client is used outside the integration adapter, plus review.
