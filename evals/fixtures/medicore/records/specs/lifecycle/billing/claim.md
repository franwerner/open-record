title: Claim lifecycle
description: A claim is drafted, submitted, accepted, partly accepted or rejected, corrected and resubmitted, then paid.
components: hospital-backend
---
## Purpose

Tracks every claim to an insurer until it is paid.

## States and transitions

- new → draft (prepare-and-submit-claim)
- draft → submitted (sent electronically, or uploaded to the insurer portal and recorded)
- submitted → accepted (the @actor:insurer accepts it in full)
- submitted → partly-accepted (the @actor:insurer accepts part)
- submitted → rejected (the @actor:insurer rejects it, with reasons)
- rejected → draft (the @actor:billing-clerk corrects it)
- partly-accepted → draft (the @actor:billing-clerk corrects the rejected part)
- accepted → paid (record-insurer-payment)
- partly-accepted → paid (record-insurer-payment of the accepted part)

## Scenarios

### Scenario: accepted and paid

- **GIVEN** a submitted claim
- **WHEN** the @actor:insurer accepts it and pays
- **THEN** it is paid

### Scenario: rejected and resubmitted

- **GIVEN** a rejected claim
- **WHEN** the @actor:billing-clerk corrects and resubmits it
- **THEN** it is submitted again
