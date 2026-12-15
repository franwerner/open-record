title: Scheduling availability
description: Staff scheduling succeeds for 99.95% of requests and portal booking for 99.9%, per calendar month.
components: hospital-backend staff-web portal
qualifies: specs/flow/scheduling/book-appointment.md specs/flow/scheduling/check-in-patient.md specs/flow/scheduling/self-book-appointment.md
---
## Purpose

Clinics depend on scheduling all day; the portal can tolerate slightly more downtime because staff can book instead.

## Scenarios

### Scenario: staff scheduling

- **GIVEN** a calendar month of production traffic
- **WHEN** staff book, reschedule, cancel and check in
- **THEN** at least 99.95% of requests succeed
- **MEASURE** successful requests divided by all staff scheduling requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: portal booking

- **GIVEN** a calendar month of production traffic
- **WHEN** a @actor:patient or @actor:caregiver books, reschedules or cancels in the portal
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all portal scheduling requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
