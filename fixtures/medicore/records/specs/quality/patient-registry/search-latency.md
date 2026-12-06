title: Patient search latency
description: Exact patient search p95 within 300 ms and approximate name search p95 within 1 s, at 50 searches per second across the network.
components: patient-registry staff-web
qualifies: specs/flow/patient-registry/search-patient.md
---
## Purpose

Every staff workflow starts with a search; it has to feel immediate at the desk and at the bedside.

## Scenarios

### Scenario: exact search

- **GIVEN** 50 searches per second across the network
- **WHEN** staff search by RUT, passport or MRN
- **THEN** results are returned within 300 ms
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: approximate name search

- **GIVEN** 50 searches per second across the network
- **WHEN** staff search by family name and date of birth
- **THEN** results are returned within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
