title: Results stored append-only; a correction is a new version
description: Result values are append-only; a correction creates a new version that needs a new acknowledgement, and earlier versions stay readable.
serves: specs/lifecycle/orders/result.md specs/flow/orders/correct-released-result.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

A clinician may have acted on a value later corrected; both must stay visible.

## Decision

Result values are stored append-only, as for signed notes. A correction is a new version with its reason and author; it needs a new acknowledgement. Earlier versions are never changed.

## Alternatives

None recorded beyond following the notes decision.

## Consequences

- Verification: a test that the orders role cannot UPDATE or DELETE result versions.
