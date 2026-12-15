title: Procedure catalogue as versioned reference data
description: The local procedure catalogue, with its SNOMED CT and FONASA mappings, is versioned reference data loaded with committee approval and billing sign-off.
serves: specs/flow/surgery/load-procedure-catalogue.md specs/flow/surgery/request-surgery.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Surgeons request from a local catalogue whose entries map to SNOMED CT and to FONASA tariff codes for billing.

## Decision

The catalogue is versioned reference data in the surgery schema, loaded through load-procedure-catalogue; each case keeps the catalogue version it was requested and performed with.

## Alternatives

None recorded beyond following the formulary approach.

## Consequences

- A FONASA code change never rewrites past cases.
