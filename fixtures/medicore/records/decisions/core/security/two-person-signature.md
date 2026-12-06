title: Second signatures by PIN re-authentication on the same device
description: For counts, witnessed wastes and double checks, the second person re-authenticates with their own PIN on the same device; both identities are stored and nobody can be their own witness.
serves: specs/rule/pharmacy/controlled-substance-rules.md specs/rule/pharmacy/high-alert-medications.md specs/flow/pharmacy/count-controlled-stock.md specs/flow/pharmacy/waste-controlled-drug.md
---
## Context

Controlled-drug counts and wastes, and high-alert double checks in MAR, need two people to sign one action.

## Decision

- The second person re-authenticates with their own PIN on the same device, in the same action.
- Both identities are stored with the action.
- The second identity must differ from the first: nobody can be their own witness.

## Alternatives

- **The second person signs from their own device or session.** Not chosen.
- **Badge scan.** Not chosen.

## Consequences

- Works at the bedside with one device.
- Verification: a test that the same user cannot sign as both people.
