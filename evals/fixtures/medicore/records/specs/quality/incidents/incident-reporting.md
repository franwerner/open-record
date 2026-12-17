title: Incident reporting speed
description: Submitting a report takes at most 1 s at p95, and a trained staff member completes a report in 2 minutes or less.
components: hospital-backend staff-web nurse-mobile
qualifies: specs/flow/incidents/report-incident.md
---
## Purpose

A slow or long report form is a reason not to report.

## Scenarios

### Scenario: submit

- **GIVEN** normal load
- **WHEN** a @actor:nurse submits a report
- **THEN** it is saved within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: report time

- **GIVEN** a trained staff member
- **WHEN** they report a fall
- **THEN** it takes 2 minutes or less
- **MEASURE** time from opening the form to submitted, per participant
- **VERIFIED-IN** manual — usability testing before go-live
