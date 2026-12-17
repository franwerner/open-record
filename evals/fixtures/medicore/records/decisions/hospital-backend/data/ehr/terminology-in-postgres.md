title: Terminologies stored and searched in PostgreSQL
description: SNOMED CT and ICD-10 are loaded into tables in the ehr schema and searched with pg_trgm; no terminology server.
serves: specs/rule/ehr/clinical-coding.md specs/flow/ehr/load-terminology-release.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Clinicians search SNOMED CT and ICD-10 as they type. Releases are loaded by the system administrator after sign-off.

## Decision

Each loaded release of SNOMED CT (Spanish descriptions) and ICD-10 MINSAL is stored in tables in the ehr schema, with previous releases kept. Search uses `pg_trgm` on accent-insensitive descriptions.

## Alternatives

- **A terminology server (Snowstorm).** Rejected: one more service to run for a search PostgreSQL can do.

## Consequences

- No SNOMED expression constraint queries (ECL); hierarchy queries must be done on the loaded relationship tables if ever needed.
- Verification: the dependency and infrastructure diff shows no terminology server; typeahead latency target.
