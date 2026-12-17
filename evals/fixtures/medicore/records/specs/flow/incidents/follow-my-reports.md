title: Follow my reports
description: A staff member who reported with their name sees their reports' status and the feedback the patient safety officer gives.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse physician pharmacist
---
## Purpose

Reporters who see something happen keep reporting. Shown to any named reporter, for example a @actor:nurse, @actor:physician or @actor:pharmacist.

## Main flow

1. The reporter opens "My reports".
2. Each named report shows its status and any feedback from the @actor:patient-safety-officer; investigation details are not shown.

## Scenarios

### Scenario: status

- **GIVEN** a @actor:nurse's named report now under review
- **WHEN** they open "My reports"
- **THEN** it shows under review and any feedback

### Scenario: no investigation details

- **GIVEN** a report with investigation findings
- **WHEN** the @actor:physician who reported it opens it
- **THEN** only status and feedback are shown
