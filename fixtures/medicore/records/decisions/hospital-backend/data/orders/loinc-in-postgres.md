title: LOINC loaded like SNOMED CT and ICD-10, stored on every result
description: LOINC is loaded into PostgreSQL through the same signed-off release flow as the other terminologies; every result stores its LOINC code and a test without a LOINC mapping cannot be released.
serves: specs/rule/orders/result-coding-and-ranges.md
depends-on: decisions/hospital-backend/data/ehr/terminology-in-postgres.md
---
## Context

Lab results must be coded in LOINC to be comparable and exchangeable.

## Decision

- LOINC releases are loaded into PostgreSQL tables through load-terminology-release, with the same clinical-informatics sign-off.
- Every lab test is mapped to a LOINC code, and every result stores the code it was released with.
- A test without a LOINC mapping cannot be released.

## Alternatives

None recorded beyond following the terminology decision.

## Consequences

- Mapping every test before go-live is a lab task on the critical path.
- Verification: a test that release fails without a LOINC mapping.
