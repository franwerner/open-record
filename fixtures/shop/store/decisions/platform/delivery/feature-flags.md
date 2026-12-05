---
title: Unfinished features hide behind flags
description: Work in progress ships dark behind feature flags, so the main branch is always releasable.
status: accepted
body-hash: 373743f5243aaf9c3bbbd4ec6b0368075841d39c7bae21366b7189b66287df0d
---

## Context

The main branch is released about 10 times a week (`decisions/platform/delivery/blue-green-deploys.md`).
Features such as a new checkout step or store credit take weeks to build. Long-lived branches drift
and merge painfully; holding releases until a feature is done blocks unrelated fixes. Some features
also need a gradual exposure: 5% of traffic first, then everyone.

## Decision

Work in progress ships dark behind feature flags, so the main branch is always releasable.

- A flag is declared in code with a key (`checkout.store-credit`), an owner team, a description and
  a removal date at most 90 days after creation.
- Flag states live in the `platform.feature_flags` table and are changed from the back office by
  platform engineers; the values are cached in Redis and in each process for 30 seconds.
- A flag can be off, on, on for a percentage of visitors (hashed on visitor id so a visitor keeps
  the same answer), or on for staff accounts only.
- Flags are evaluated on the server only; the storefront receives the resulting page, never the
  flag list.
- Code behind an off flag must not change shared data formats or run migrations that the flag-off
  path cannot handle.
- A flag past its removal date fails a weekly check that opens a cleanup task for its owner; once
  a flag is fully on for 14 days, it is removed with its dead branch.
- Every flag change is recorded with who, when and the old and new state.

## Alternatives

- **Long-lived feature branches.** Rejected: merges get harder every week, and the branch is not
  tested with the rest of the code.
- **A third-party flag service.** Rejected: an external dependency in every request path for a
  few dozen flags.
- **Configuration files per environment.** Rejected: changing a flag would need a deploy.

## Consequences

- Both paths of a flag are tested while it exists, which doubles some tests.
- Unremoved flags are debt; the 90-day limit keeps them under about 30 at a time.
- A feature can be turned off in 30 seconds without a release.
