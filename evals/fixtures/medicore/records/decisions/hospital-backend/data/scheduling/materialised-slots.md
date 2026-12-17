title: Slots are materialised rows, generated 6 months ahead
description: Slots are stored as rows generated from schedule templates 6 months ahead by a nightly job, because slot states and locking need rows.
serves: specs/lifecycle/scheduling/slot.md specs/flow/scheduling/define-clinician-schedule.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md decisions/hospital-backend/runtime/scheduled-jobs-shedlock.md
---
## Context

A slot has its own states (open, offered, booked, blocked) and two people can try to book it at once.

## Decision

Slots are stored as rows in the scheduling schema, generated from schedule templates. A nightly job keeps every template generated 6 months ahead; saving or changing a template regenerates its open slots immediately.

## Alternatives

- **Computing slots from templates on the fly.** Rejected: slot states and locking need rows to hold them.

## Consequences

- Storage grows with clinicians times 6 months of slots.
- Template changes must regenerate open slots without touching booked ones.
- Verification: a migration linter, and a test of regeneration after a template change.
