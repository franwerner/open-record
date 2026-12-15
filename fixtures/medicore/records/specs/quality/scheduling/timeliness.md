title: Reminder, offer and no-show timeliness
description: Reminders go out within 5 minutes of due, waitlist offers within 2 minutes of a slot release, and no-shows are marked within 5 minutes of the 30-minute mark, each for 99% of cases.
components: hospital-backend integration
qualifies: specs/process/scheduling/send-appointment-reminders.md specs/process/scheduling/offer-freed-slot-to-waitlist.md specs/process/scheduling/mark-no-shows.md
---
## Purpose

Timed behaviour that drifts is useless: a late 2-hour reminder, a late offer on a 2-hour window, a late no-show that keeps a worklist cluttered.

## Scenarios

### Scenario: reminder sent on time

- **GIVEN** production traffic
- **WHEN** a reminder falls due
- **THEN** it is handed to @actor:messaging-gateway within 5 minutes
- **MEASURE** p99 of time from due time to sent, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: offer sent promptly

- **GIVEN** production traffic
- **WHEN** a slot matching a waiting entry is released
- **THEN** the offer is sent within 2 minutes
- **MEASURE** p99 of time from release to offer sent, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: no-show marked promptly

- **GIVEN** production traffic
- **WHEN** an appointment reaches 30 minutes after its start without check-in
- **THEN** it is marked no-show within 5 minutes
- **MEASURE** p99 of delay after the 30-minute mark, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
