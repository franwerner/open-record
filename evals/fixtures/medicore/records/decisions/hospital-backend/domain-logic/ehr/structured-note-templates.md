title: Notes as per-type templates with sections
description: Each note type has a template of sections, stored as structured JSON, with sanitised rich text inside each section.
serves: specs/flow/ehr/write-clinical-note.md
---
## Context

Note types (progress, admission, ED, outpatient, discharge summary, nursing, pharmacotherapy) have expected contents.

## Decision

Each note type has a template of named sections. A note is stored as structured JSON, one entry per section, with sanitised rich text inside each section.

## Alternatives

- **A single free-text body.** Not chosen.

## Consequences

- Sections can be read separately (for example the plan of the last progress note).
- Template changes must keep older notes readable in the template they were written with.
- Verification: a migration linter, and a test that unsanitised markup is stripped.
