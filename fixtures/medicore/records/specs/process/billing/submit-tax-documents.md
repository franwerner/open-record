title: Submit tax documents
description: Every issued boleta, factura or credit note is sent to the DTE provider, which signs it and submits it to the SII; acceptance or rejection is recorded.
components: hospital-backend integration
initiated-by: dte-provider
---
## Purpose

Tax documents reach the SII through the certified @actor:dte-provider, which reports back.

## Trigger

A result from the @actor:dte-provider for a document MediCore sent: SII acceptance or rejection.

## Main flow

1. When a document is issued, it is sent to the @actor:dte-provider through the integration engine.
2. When the @actor:dte-provider reports the SII result, the document becomes accepted or rejected.
3. A rejection is flagged to the @actor:billing-clerk with the SII reason.

## Edge cases

- The same result delivered twice is applied once.
- A document with no SII result 24 hours after it was sent is flagged to the billing manager.

## Scenarios

### Scenario: accepted

- **GIVEN** an issued boleta
- **WHEN** the @actor:dte-provider reports acceptance
- **THEN** it is accepted

### Scenario: rejected

- **GIVEN** an issued factura
- **WHEN** the SII rejects it
- **THEN** it is rejected and flagged to the @actor:billing-clerk with the reason
