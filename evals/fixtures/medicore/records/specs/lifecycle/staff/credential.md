title: Credential lifecycle
description: A credential is pending verification, verified, expiring within 60 days, expired, or revoked.
components: hospital-backend
---
## Purpose

Defines whether a credential counts.

## States and transitions

- new → pending-verification (record-credential)
- pending-verification → verified (verify-credential)
- verified → expiring (60 days before its expiry or its re-verification due date)
- expiring → verified (renewed or re-verified)
- expiring → expired (its expiry or re-verification date passes)
- expired → verified (renewed and verified)
- verified → revoked (the @actor:credentialing-officer revokes it, with a reason)
- expiring → revoked (the @actor:credentialing-officer revokes it, with a reason)

## Scenarios

### Scenario: renewed in time

- **GIVEN** an expiring ACLS
- **WHEN** the renewal is recorded and verified
- **THEN** it is verified again

### Scenario: expired invalid

- **GIVEN** an expired BLS
- **WHEN** credentials are checked
- **THEN** it does not count
