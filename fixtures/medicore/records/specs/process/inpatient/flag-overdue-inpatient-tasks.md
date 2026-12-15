title: Flag overdue inpatient tasks
description: Every minute, overdue vitals, risk reassessments, unacknowledged handovers, unconfirmed provisional isolations, overdue leave returns and unsigned discharge summaries are flagged to the right person.
components: hospital-backend
initiated-by: clock
---
## Purpose

Ward deadlines live in one job, so none depends on someone remembering. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Each of these, once overdue, is flagged once to the person named:

| Overdue item | Due | Flagged to |
|---|---|---|
| Vital signs | the frequency set for the patient, or default-vitals-frequency | the responsible @actor:nurse |
| Braden or Downton reassessment | 72 hours after the last | the responsible @actor:nurse |
| Handover acknowledgement | 60 minutes after the handover was written | the ward's head nurse |
| Provisional isolation | 24 hours after it was set | the @actor:infection-control-nurse |
| Return from leave | 48 hours after departure | the ward's head nurse |
| Discharge summary | 24 hours after the discharge order | the responsible @actor:physician |

2. A flag clears when the overdue item is done.

## Edge cases

- An item already flagged is not flagged again.

## Scenarios

### Scenario: vitals overdue

- **GIVEN** a patient on 4-hourly vitals last recorded 4 hours ago
- **WHEN** the job runs
- **THEN** the responsible @actor:nurse sees overdue vitals for them

### Scenario: flag clears

- **GIVEN** an overdue Braden flag
- **WHEN** the @actor:nurse records the Braden reassessment
- **THEN** the flag clears

### Scenario: flagged once

- **GIVEN** an unacknowledged handover already flagged
- **WHEN** the job runs again
- **THEN** no second flag is raised
