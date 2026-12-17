title: Timeline load time
description: The first page of a timeline with a 10-year history (about 5,000 entries) loads within 2 s at p95.
components: hospital-backend staff-web
qualifies: specs/flow/ehr/view-patient-timeline.md
---
## Purpose

Long-standing patients have long histories; the timeline must stay fast for them.

## Scenarios

### Scenario: long history

- **GIVEN** a patient with a 10-year history of about 5,000 entries
- **WHEN** a @actor:physician opens the timeline
- **THEN** the first page is shown within 2 s
- **MEASURE** p95 of time to first page, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
