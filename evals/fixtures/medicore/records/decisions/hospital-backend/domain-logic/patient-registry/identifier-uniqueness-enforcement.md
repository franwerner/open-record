title: Identifier uniqueness: partial unique index plus domain check
description: RUT and passport uniqueness is guaranteed by a partial unique index on the blind index over non-merged records, with a domain check in front for the user-facing message.
serves: specs/rule/patient-registry/single-patient-identity.md
depends-on: decisions/hospital-backend/security/patient-registry/identifier-encryption.md decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

single-patient-identity forbids two non-merged records with the same RUT, or the same passport and issuing country. Two receptionists can register the same person at the same moment at different sites.

## Decision

- The guarantee is a PostgreSQL partial unique index over records that are not merged, on the HMAC blind index of the RUT, and on the blind index of passport plus issuing country.
- A domain check runs first, so the @actor:receptionist gets the "already exists" message with the existing record. The index catches the race the check cannot.

## Alternatives

- **Domain check only.** Rejected: it cannot prevent two concurrent registrations.

## Consequences

- A unique-violation from the index must be translated into the same user-facing message as the domain check.
- Verification: a pattern rule that nothing inserts patient identities outside the registry, plus the rule spec's property-based test, including concurrent registrations.
