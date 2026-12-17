title: Tax document lifecycle
description: A DTE is issued, accepted or rejected by the SII, re-issued after rejection, and voided only by a credit note.
components: hospital-backend
---
## Purpose

Tracks each boleta, factura or credit note through the SII.

## States and transitions

- new → issued (a payment or invoice creates it; it is sent to the @actor:dte-provider)
- issued → accepted (the SII accepts it, as reported by the @actor:dte-provider)
- issued → rejected (the SII rejects it)
- rejected → issued (corrected and re-issued)
- accepted → voided (a nota de crédito voids it)

## Scenarios

### Scenario: accepted

- **GIVEN** an issued boleta
- **WHEN** the @actor:dte-provider reports SII acceptance
- **THEN** it is accepted

### Scenario: voided only by credit note

- **GIVEN** an accepted boleta
- **WHEN** someone tries to delete it
- **THEN** it stays accepted; only a credit note voids it
