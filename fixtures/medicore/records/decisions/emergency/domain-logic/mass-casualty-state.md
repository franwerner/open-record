title: Mass-casualty mode is audited domain state per hospital
description: Mass-casualty mode is stored as audited per-hospital state in the emergency schema, not as a feature flag.
serves: specs/flow/emergency/activate-mass-casualty-mode.md specs/flow/emergency/deactivate-mass-casualty-mode.md
---
## Context

Mass-casualty mode changes triage, registration, timers and the board for one hospital's ED, and is switched by clinical staff.

## Decision

The mode is state in the emergency schema, one per hospital, with who activated or deactivated it, when and why. It is not a feature flag.

## Alternatives

- **A feature flag.** Rejected: it is a clinical event switched by clinicians, which must be audited and visible like any other clinical action, not an operational toggle.

## Consequences

- Each ED independently in or out of the mode.
- Verification: a test that activation at one hospital leaves the others unchanged.
