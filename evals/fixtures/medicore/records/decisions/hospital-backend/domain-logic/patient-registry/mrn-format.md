title: MRN: 8-digit sequence plus Luhn check digit
description: MRNs are an 8-digit number from a central database sequence plus a Luhn check digit, with no site or meaning encoded.
serves: specs/rule/patient-registry/single-patient-identity.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The MRN is issued centrally, once per person for the whole network, never reused, and is typed and read aloud by staff.

## Decision

An MRN is 8 digits from a central PostgreSQL sequence in the patient-registry schema, followed by one Luhn check digit: 9 digits in total. No site, date or other meaning is encoded in it. There is no legacy format to match.

## Alternatives

- **No check digit.** Not chosen: a check digit catches most typing errors before they reach the wrong record.
- **Per-site prefixes.** Ruled out by single-patient-identity.

## Consequences

- An MRN with a wrong check digit can be rejected at input, before any lookup.
- 8 digits allow 100 million MRNs.
- Verification: a property-based test that every issued MRN passes the Luhn check and is never issued twice.
