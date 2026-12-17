title: Column encryption for RUT and passport, with an HMAC blind index
description: RUT and passport numbers are encrypted at column level; exact search and uniqueness use an HMAC blind index.
serves: specs/flow/patient-registry/search-patient.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The national ID in Chile is the RUT. RUT and passport numbers identify a person outside MediCore, so a leaked database must not expose them. Staff still need exact search on them.

## Decision

- RUT and passport number are encrypted at column level.
- An HMAC of each normalised value is stored alongside it as a blind index. Exact search and the uniqueness check use the blind index, never the plaintext.

## Alternatives

- **Disk or database-level encryption only.** Rejected: it does not protect the values from anyone with database access.

## Consequences

- The encryption key and the HMAC key are secrets that must be managed and rotated; rotating the HMAC key means recomputing the blind index.
- Approximate search on RUT or passport is not possible; only exact match.
- Verification: SAST, plus a test that RUT and passport never appear in plaintext in the database or in logs.
