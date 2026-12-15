title: Arrival and triage latency
description: Registering an arrival and saving a triage each complete within 1 s at p95.
components: hospital-backend staff-web
qualifies: specs/flow/emergency/register-ed-arrival.md specs/flow/emergency/triage-patient.md
---
## Purpose

Arrival and triage happen with the patient in front of the nurse.

## Scenarios

### Scenario: arrival

- **GIVEN** normal ED load across the 4 hospitals
- **WHEN** an arrival is registered
- **THEN** the visit is created within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: triage

- **GIVEN** normal ED load across the 4 hospitals
- **WHEN** a triage is saved
- **THEN** it is saved within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
