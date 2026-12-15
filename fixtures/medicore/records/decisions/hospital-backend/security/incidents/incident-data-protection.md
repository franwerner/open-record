title: Incidents in their own schema, filtered in one layer, narratives encrypted
description: Incidents are readable only through the incidents module with one hospital-and-role filter; narratives, findings and disclosure notes are column-encrypted like sensitive clinical categories.
serves: specs/rule/incidents/incident-confidentiality.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md decisions/hospital-backend/security/ehr/sensitive-category-encryption.md
---
## Context

Incidents are confidential, and their narratives can name staff and patients.

## Decision

- Incidents live in the incidents schema, readable only through the incidents module.
- Every read goes through one query layer that applies the hospital and role filter of incident-confidentiality.
- Narratives, investigation findings and disclosure notes are column-encrypted with the same mechanism as the sensitive clinical categories.

## Alternatives

- **Database-level encryption only.** Rejected: same reasoning as for the sensitive clinical categories.

## Consequences

- Narratives cannot be searched by content in the database.
- Verification: tests of each visibility rule through the query layer, and that stored narratives are not plaintext.
