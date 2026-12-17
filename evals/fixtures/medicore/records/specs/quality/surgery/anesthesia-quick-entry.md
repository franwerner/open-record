title: Anesthesia vitals quick entry
description: A vitals set saves within 500 ms at p95, and a trained anesthesiologist enters one in 15 seconds or less.
components: hospital-backend staff-web
qualifies: specs/flow/surgery/record-anesthesia.md
---
## Purpose

Vitals every 5 minutes by hand must not distract from the patient.

## Scenarios

### Scenario: save

- **GIVEN** normal OR load on a 10-inch rugged tablet
- **WHEN** a vitals set is saved
- **THEN** it is saved within 500 ms
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: entry time

- **GIVEN** a trained @actor:anesthesiologist
- **WHEN** they enter one vitals set on the quick-entry screen
- **THEN** it takes 15 seconds or less
- **MEASURE** time from opening the entry to saved, per participant
- **VERIFIED-IN** manual — usability testing before go-live
