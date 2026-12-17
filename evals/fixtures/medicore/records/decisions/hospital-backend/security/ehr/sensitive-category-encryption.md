title: Column encryption for mental health, HIV and genetic entries
description: Entries in the mental health, HIV and genetic categories are encrypted at column level, so a database dump does not reveal them.
serves: specs/rule/ehr/portal-record-visibility.md
---
## Context

Mental health, HIV and genetic information carries extra legal and personal risk.

## Decision

The content of notes and documents in these three categories is encrypted at column level (document files with their own key in object storage).

## Alternatives

- **Database-level encryption only.** Rejected: a database dump must not reveal these categories.

## Consequences

- These entries cannot be searched by content in the database.
- Their keys are secrets to manage and rotate.
- Verification: a test that the stored content of a sensitive entry is not plaintext.
