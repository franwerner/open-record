title: Immutable internal patient key; merge changes only the mapping
description: Modules reference an immutable internal patient key; the registry maps MRNs to keys, so a merge or unmerge changes only that mapping and nothing is re-pointed in other modules.
serves: specs/rule/patient-registry/merged-record-redirect.md specs/flow/patient-registry/merge-duplicate-patients.md specs/flow/patient-registry/unmerge-patients.md specs/flow/patient-registry/identify-unidentified-patient.md
depends-on: decisions/hospital-backend/structure/modular-monolith.md
---
## Context

A merge has to make all of a person's data (encounters, notes, orders, appointments, prescriptions, charges) appear on the surviving record, across about 15 modules, and an unmerge within 90 days has to separate it again.

## Decision

- Every record has an immutable internal patient key, never shown to users. Other modules store this key, not the MRN, for everything they record.
- Patient-registry owns the mapping from MRN to key and from key to surviving record. A merge or unmerge changes only this mapping, atomically, inside patient-registry. Nothing is physically re-pointed in other modules.
- Data created on the survivor after a merge carries the survivor's key; the merged record's key identifies everything it held at merge time, which is what unmerge needs.

## Alternatives

- **Each module re-points its own rows on `patients-merged`.** Rejected: a half-finished merge across 15 modules is a clinical risk.

## Consequences

- Every module that shows or groups a patient's data must resolve keys through patient-registry: "all data of this person" means all keys mapped to the survivor.
- "Re-pointed" in the merge specs is implemented by the mapping, not by updates in other schemas.
- Verification: access rules between packages pre-merge, plus review.
