title: Logs identify patients by MRN only
description: Patient-registry logs identify a patient only by MRN; names, RUTs, passports, phones and addresses are never logged.
depends-on: decisions/hospital-backend/security/patient-registry/identifier-encryption.md
---
## Context

Logs are copied to more places and read by more people than the database. Encrypting RUT and passport in the database would be pointless if they appeared in logs.

## Decision

Logs identify a patient only by MRN. Names, RUT, passport numbers, phones, emails and addresses are never logged, at any level.

## Alternatives

- **Masking personal data in logs.** Rejected: one missed field leaks data. Logging only MRNs is simpler to enforce.

## Consequences

- Investigating an incident means looking up the MRN in the application.
- Verification: a test that none of these fields appears in log output.
