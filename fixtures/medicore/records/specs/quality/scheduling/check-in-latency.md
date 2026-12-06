title: Check-in latency
description: Check-in, including billing's answer, completes within 3 s at p95.
components: scheduling billing
qualifies: specs/flow/scheduling/check-in-patient.md
---
## Purpose

Check-in waits for billing with a queue at the desk.

## Scenarios

### Scenario: check-in with billing

- **GIVEN** normal morning check-in load
- **WHEN** a @actor:receptionist checks a patient in and billing settles the payment
- **THEN** check-in completes within 3 s, including billing's answer
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
