title: Vitals save latency and entry time
description: Saving vitals on nurse-mobile takes at most 1 s at p95, and a trained nurse enters a full set with pain in 60 s or less.
components: hospital-backend nurse-mobile
qualifies: specs/flow/inpatient/record-vital-signs.md
---
## Purpose

Vitals are entered many times a day per patient; every second counts at the bedside.

## Scenarios

### Scenario: save latency

- **GIVEN** normal ward load across the 4 hospitals
- **WHEN** a @actor:nurse saves vitals on nurse-mobile
- **THEN** the save completes within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: entry time

- **GIVEN** a trained @actor:nurse at the bedside
- **WHEN** they enter a full set of vitals with pain on nurse-mobile
- **THEN** it takes 60 seconds or less
- **MEASURE** time from opening the entry to saved, per participant
- **VERIFIED-IN** manual — usability testing before go-live
