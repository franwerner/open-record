title: Verify a credential in the registry
description: The credentialing officer checks the public Superintendencia de Salud registry by hand at hire, at every contract renewal and at least yearly, and records the result with the registry printout.
components: hospital-backend staff-web
initiated-by: credentialing-officer
---
## Purpose

The Superintendencia de Salud registry of individual providers is the legal proof a professional may practise. It has no usable API, so the @actor:credentialing-officer checks it by hand.

## Main flow

1. The @actor:credentialing-officer looks up the staff member in the public registry by RUT.
2. They record the result (registered or not, profession, specialties) and upload the registry printout.
3. The credential becomes verified; the next re-verification is due in a year, or at the next contract renewal if earlier.

## Branches

- **[2] not found or differing**: the credential is not verified; the staff member cannot be rostered for shifts needing it.

## Errors facing the actor

- No printout uploaded: "Upload the registry printout". Nothing is verified.

## Scenarios

### Scenario: verified

- **GIVEN** a new nurse
- **WHEN** the @actor:credentialing-officer finds them in the registry and uploads the printout
- **THEN** the registration is verified until the next re-check

### Scenario: not in registry

- **GIVEN** a physician not found in the registry
- **WHEN** the result is recorded
- **THEN** the credential stays unverified
