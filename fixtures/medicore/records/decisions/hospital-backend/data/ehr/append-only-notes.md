title: Notes stored append-only with a content hash
description: Notes and addenda live in append-only tables (no UPDATE or DELETE grant for the module's role), with a content hash stored at signing.
serves: specs/rule/ehr/signed-notes-are-immutable.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Signed notes must never change, and that must hold even against a bug in the application.

## Decision

- Signed notes and addenda are stored in append-only tables. The ehr module's database role has no UPDATE or DELETE grant on them.
- At signing, a hash of the note's content is stored with it.
- Status changes (co-signed, entered-in-error) are recorded as new rows, never by changing the note.

## Alternatives

- **Application checks only.** Not chosen: a single bug could change a signed note.

## Consequences

- Any tampering is detectable by recomputing the hash.
- Verification: a test that the module role cannot UPDATE or DELETE these tables, and a hash check on every read in tests.
