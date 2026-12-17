title: Record a credential
description: The credentialing officer records a credential with expiry (specialty certification, BLS, ACLS, PALS, radiation protection) with its evidence.
components: hospital-backend staff-web
initiated-by: credentialing-officer
---
## Purpose

Expiring credentials decide who can work where. Recorded by the @actor:credentialing-officer.

## Main flow

1. The @actor:credentialing-officer records the credential type, issuer, issue and expiry dates, and uploads the certificate.
2. It is verified on recording, or pending verification when it needs a registry check.

## Errors facing the actor

- No expiry for an expiring type: "Enter the expiry date". Nothing is saved.
- Expiry in the past: "This credential is already expired". Nothing is saved.

## Scenarios

### Scenario: ACLS recorded

- **GIVEN** an ED physician
- **WHEN** the @actor:credentialing-officer records ACLS valid two years with the certificate
- **THEN** it is verified with its expiry

### Scenario: already expired

- **GIVEN** a BLS certificate that expired last month
- **WHEN** it is recorded
- **THEN** the message "This credential is already expired" is shown
