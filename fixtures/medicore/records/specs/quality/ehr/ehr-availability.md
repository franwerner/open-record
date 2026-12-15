title: EHR and portal record availability
description: The EHR succeeds for 99.99% of requests per month; the portal record view loads within 2 s at p95 and is available 99.9% per month.
components: hospital-backend portal staff-web
qualifies: specs/flow/ehr/view-patient-timeline.md specs/flow/ehr/write-clinical-note.md specs/flow/ehr/view-own-record-in-portal.md
---
## Purpose

Clinicians cannot work without the record; patients can wait a little longer than clinicians.

## Scenarios

### Scenario: EHR availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** clinicians read and write the record
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all EHR requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: portal record view

- **GIVEN** normal portal load
- **WHEN** a @actor:patient opens their record
- **THEN** it is shown within 2 s
- **MEASURE** p95 of time to shown, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: portal availability

- **GIVEN** a calendar month of production traffic
- **WHEN** patients and caregivers open their record
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all portal record requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
