title: Submit a claim
description: The billing clerk submits a claim (fee-for-service, PAD or GRD) electronically to FONASA and the four largest ISAPREs, or generates the file for other ISAPREs, uploads it to their portal and records the submission.
components: hospital-backend integration staff-web
initiated-by: billing-clerk
---
## Purpose

Insurers pay what is claimed correctly. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk reviews a drafted claim (fee-for-service, PAD package or GRD).
2. For FONASA, Banmédica, Colmena, Consalud or Cruz Blanca, it is sent electronically to the @actor:insurer through the integration engine.
3. The claim is submitted.

## Branches

- **[2] another ISAPRE**: MediCore generates the claim file; the @actor:billing-clerk uploads it to that insurer's portal and records the submission date and reference.

## Errors facing the actor

- Missing data the insurer requires (for example no GRD on a GRD claim): the missing items are named. Nothing is sent.

## Scenarios

### Scenario: electronic

- **GIVEN** a drafted Colmena claim
- **WHEN** the @actor:billing-clerk submits it
- **THEN** it is sent electronically and submitted

### Scenario: portal upload

- **GIVEN** a claim for a smaller ISAPRE
- **WHEN** the @actor:billing-clerk generates the file, uploads it and records the reference
- **THEN** it is submitted with that reference
