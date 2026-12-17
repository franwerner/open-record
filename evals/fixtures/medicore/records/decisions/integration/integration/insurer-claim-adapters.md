title: One claim adapter per electronic insurer, files for the rest
description: FONASA, Banmédica, Colmena, Consalud and Cruz Blanca each get an integration adapter; other ISAPREs get a generated claim file uploaded by hand.
serves: specs/flow/billing/submit-claim.md specs/process/billing/receive-claim-responses.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

Each insurer has its own claim format and channel; only the largest justify an electronic connection.

## Decision

- An integration adapter per electronic @actor:insurer: FONASA, Banmédica, Colmena, Consalud, Cruz Blanca, for fee-for-service, PAD and GRD claims and their responses.
- For other ISAPREs, MediCore generates the claim file; the @actor:billing-clerk uploads it to the insurer portal.

## Alternatives

None recorded.

## Consequences

- Adding an insurer electronically is a new adapter, not a billing change.
