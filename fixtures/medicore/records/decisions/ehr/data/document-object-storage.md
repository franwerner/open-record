title: Clinical documents in S3-compatible object storage in Chile
description: Uploaded files are stored encrypted in S3-compatible object storage hosted in Chile, with metadata in PostgreSQL and a malware scan on upload.
serves: specs/flow/ehr/upload-clinical-document.md specs/quality/ehr/document-upload.md
depends-on: decisions/platform/security/data-residency-chile.md
---
## Context

Scans and reports up to 25 MB each accumulate for at least 15 years.

## Decision

- Files are stored in S3-compatible object storage hosted in Chile, encrypted at rest.
- Their metadata (patient, type, date, category, uploader, encounter) is in PostgreSQL in the ehr schema.
- Every upload is scanned for malware before it is stored.

## Alternatives

- **Files in PostgreSQL.** Not chosen.

## Consequences

- Backups must cover the object storage as well as the database, under the same retention.
- Verification: a test that an infected file is refused, and the data residency review.
