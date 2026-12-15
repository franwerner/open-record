title: Patient name search with pg_trgm and fuzzystrmatch
description: Approximate name search and duplicate detection use PostgreSQL pg_trgm and fuzzystrmatch, accent-insensitive and aware of Chilean two-surname names; no separate search engine.
serves: specs/flow/patient-registry/search-patient.md specs/process/patient-registry/detect-potential-duplicates.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

The network is in Chile. Names are Spanish, with two surnames, and are often typed with or without accents. Search and duplicate detection both need approximate, phonetic matching.

## Decision

Name matching uses the PostgreSQL extensions `pg_trgm` (similarity) and `fuzzystrmatch` (phonetic), on accent-insensitive normalised names, with both surnames indexed. There is no separate search engine.

## Alternatives

- **OpenSearch.** Rejected for now: one more store to run and keep in sync. Can be revisited if search needs outgrow PostgreSQL.

## Consequences

- No synchronisation between database and search index.
- `fuzzystrmatch` phonetic algorithms are designed for English; how well they handle Spanish names has to be checked against real data.
- Verification: the dependency and infrastructure diff shows no search engine; search tests with accented and two-surname names.
