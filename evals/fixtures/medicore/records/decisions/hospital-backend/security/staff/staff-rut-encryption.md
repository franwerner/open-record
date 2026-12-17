title: Staff RUT encrypted with a blind index, like patients
description: Staff are keyed by an internal id; the RUT is unique and stored with column encryption and an HMAC blind index, as for patients.
serves: specs/process/staff/sync-staff-from-erp.md
depends-on: decisions/hospital-backend/security/patient-registry/identifier-encryption.md
---
## Context

Staff RUTs identify people outside MediCore, exactly as patient RUTs do.

## Decision

- Staff are keyed by MediCore's own internal id.
- The RUT is unique per staff member, encrypted at column level, with an HMAC blind index for exact matching (ERP sync, registry lookups), using the same mechanism as patient identifiers.

## Alternatives

- **RUT as the key.** Not chosen.

## Consequences

- Verification: a test that staff RUTs are not stored in plaintext.
