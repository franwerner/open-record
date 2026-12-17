title: Incidents availability
description: At least 99.9% of incident requests succeed per calendar month.
components: hospital-backend staff-web
qualifies: specs/flow/incidents/report-incident.md
---
## Purpose

Reporting should always be possible; review work tolerates short outages.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic
- **WHEN** staff report and patient safety officers work incidents
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all incidents requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana
