title: Merged records redirect to the survivor
description: A merged-away MRN always resolves to the surviving record; data sent to it is redirected and logged, never refused.
components: hospital-backend
---
## Purpose

After a merge, references to the merged-away MRN keep arriving: from wristbands, printed labels, other modules and external systems. Clinical work must not be blocked by them, and nothing may end up attached to a record nobody looks at.

## Rule

- Once MRN X is merged into MRN Y, any lookup of X returns Y and says that X was merged into it.
- Nothing new is ever attached to X. Data addressed to X is redirected automatically to Y and the redirect is logged. It is never refused: a clinician at the bedside must not be blocked.
- X becomes active again only through an unmerge by the @actor:him-officer, within 90 days of the merge.

## Scenarios

### Scenario: lookup of a merged MRN

- **GIVEN** MRN X has been merged into MRN Y
- **WHEN** anyone looks up X
- **THEN** record Y is returned with a notice that X was merged into Y

### Scenario: data sent to a merged MRN is redirected

- **GIVEN** MRN X has been merged into MRN Y
- **WHEN** an order is placed against X
- **THEN** the order is attached to Y, a redirect from X to Y is logged, and the person placing it is not blocked

### Scenario: unmerge within 90 days

- **GIVEN** MRN X was merged into MRN Y 90 days ago
- **WHEN** the @actor:him-officer unmerges them
- **THEN** X is active again

### Scenario: unmerge after 90 days refused

- **GIVEN** MRN X was merged into MRN Y 91 days ago
- **WHEN** the @actor:him-officer tries to unmerge them
- **THEN** the unmerge is refused and X stays merged
