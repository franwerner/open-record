title: Housekeeping is a role inside nurse-mobile
description: Housekeeping staff use nurse-mobile with a housekeeping role instead of a separate app.
serves: specs/flow/inpatient/mark-bed-clean.md
---
## Context

@actor:housekeeping-staff receive and close cleaning requests on a phone.

## Decision

nurse-mobile has a housekeeping role, which shows only cleaning requests for the user's wards.

## Alternatives

- **A separate housekeeping app.** Rejected: one more app means one more release pipeline.

## Consequences

- nurse-mobile must strictly separate what each role sees: housekeeping must not reach clinical data.
