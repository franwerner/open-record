title: Pharmacy availability
description: Inpatient pharmacy functions succeed for 99.99% of requests per month; outpatient dispensing for 99.9%.
components: hospital-backend staff-web
qualifies: specs/flow/pharmacy/prescribe-medication.md specs/flow/pharmacy/verify-prescription.md specs/flow/pharmacy/dispense-outpatient-prescription.md
---
## Purpose

Inpatient medication runs 24/7; outpatient dispensing tolerates slightly more downtime.

## Scenarios

### Scenario: inpatient

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** clinicians prescribe and pharmacists verify and dispense for inpatients
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all inpatient pharmacy requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: outpatient dispensing

- **GIVEN** a calendar month of production traffic
- **WHEN** pharmacists dispense take-home prescriptions
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all outpatient dispensing requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
