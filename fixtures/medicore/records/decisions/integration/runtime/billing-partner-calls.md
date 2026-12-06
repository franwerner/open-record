title: Billing partner calls: I-Med synchronous, Acepta asynchronous, grouper with 15 s timeout
description: I-Med is called synchronously within the 10 s check-in budget; Acepta asynchronously and idempotently per document, with Acepta managing CAF folios; the 3M grouper synchronously with a 15 s timeout and an hourly-retried pending queue.
serves: specs/flow/billing/settle-at-check-in.md specs/process/billing/submit-tax-documents.md specs/flow/billing/code-discharge-for-grd.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

Billing depends on three partners with different needs: I-Med while the patient waits, Acepta for every tax document, the grouper for GRD.

## Decision

- **I-Med** (@actor:bono-provider): synchronous call through an integration adapter, inside scheduling's 10-second check-in budget; past that, payment pending.
- **Acepta** (@actor:dte-provider): asynchronous through an integration adapter, idempotent per document. Acepta manages the SII CAF folios; MediCore never handles CAF files or the signing certificate.
- **3M IR-GRD grouper**: synchronous call through an integration adapter to the grouper server in the private cloud, 15-second timeout; on failure the stay waits in a pending-grouping queue retried every hour.

## Alternatives

None recorded.

## Consequences

- A partner outage never blocks check-in or discharge.
- Verification: injected failures for each partner, pre-release.
