title: Duplicate detection freshness
description: A candidate duplicate reaches the him-officer queue within 5 minutes of the triggering event for 99% of events.
components: hospital-backend
qualifies: specs/process/patient-registry/detect-potential-duplicates.md
---
## Purpose

The sooner a duplicate is seen, the less data is split between two records.

## Scenarios

### Scenario: candidate queued promptly

- **GIVEN** production traffic
- **WHEN** a registration or demographic change produces a candidate pair
- **THEN** the pair is in the @actor:him-officer queue within 5 minutes of the event
- **MEASURE** p99 of time from event to queue item, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
