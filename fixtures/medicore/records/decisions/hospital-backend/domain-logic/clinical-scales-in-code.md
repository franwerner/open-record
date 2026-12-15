title: Clinical scales fixed in code and versioned with releases
description: NEWS2, Braden, Downton, Glasgow and other clinical scales are implemented in code and change only through a reviewed release.
serves: specs/rule/inpatient/news2-escalation.md specs/rule/inpatient/nursing-assessment-schedule.md
---
## Context

Clinical scales turn observations into scores that drive escalation and prevention. A change to a scale changes clinical behaviour.

## Decision

Scales (NEWS2, Braden, Downton, Glasgow and any added later) are implemented in code and versioned with releases. Every stored score records the scale version that produced it.

## Alternatives

- **Configurable reference data.** Rejected: a scale change is a clinical change that must be reviewed, and configuration would let it change without that review.

## Consequences

- Changing a scale needs a release.
- Verification: property-based tests of each scale against its published definition.
