title: Staff documents in the clinical document storage, separate area
description: Registry printouts and credential certificates are stored in the same object storage in Chile as clinical documents, in a separate staff area.
serves: specs/flow/staff/verify-credential.md specs/flow/staff/record-credential.md
depends-on: decisions/hospital-backend/data/ehr/document-object-storage.md
---
## Context

Credentialing produces evidence files.

## Decision

Registry printouts and certificates are stored in the same S3-compatible object storage in Chile as clinical documents, in a separate staff area with its own access rules.

## Alternatives

None recorded.

## Consequences

- One storage to operate and back up.
