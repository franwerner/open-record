title: Patient registry availability
description: At least 99.95% of search and registration requests succeed per calendar month, 24/7.
components: patient-registry
qualifies: specs/flow/patient-registry/search-patient.md specs/flow/patient-registry/register-patient.md
---
## Purpose

Hospitals run 24/7, and nothing clinical can start without finding or registering the patient.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** staff search for and register patients
- **THEN** at least 99.95% of requests succeed, about 22 minutes of failure per month at most
- **MEASURE** successful requests divided by all requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
