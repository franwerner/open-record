title: FDB MedKnowledge loaded into PostgreSQL, checks in-process
description: FDB MedKnowledge data files are loaded monthly into the pharmacy schema; safety checks run in-process with no external call; P&T local limits take precedence.
serves: specs/rule/pharmacy/prescribing-safety-checks.md specs/flow/pharmacy/load-drug-knowledge-base.md specs/quality/pharmacy/safety-check-latency.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Interaction, dose and renal checks need a drug knowledge base; FDB MedKnowledge is licensed as data files.

## Decision

- Each monthly FDB release is loaded into tables in the pharmacy schema after pharmacist sign-off; the previous release is kept.
- Safety checks run in-process at prescribing time, with no external API.
- P&T local dose limits are in their own table and take precedence over FDB.

## Alternatives

- **An external drug-checking API.** Ruled out; the reasons were not recorded.

## Consequences

- Checks keep working when external networks are down.
- Verification: the dependency diff shows no drug-checking service; tests that a local limit overrides FDB.
