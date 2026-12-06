title: Registration latency
description: From submit to MRN issued p95 within 2 s, excluding the registry call; the unverified path with the circuit breaker open is also within 2 s.
components: patient-registry staff-web
qualifies: specs/flow/patient-registry/register-patient.md
---
## Purpose

A @actor:receptionist registers patients with a queue in front of them; MediCore's own time must stay short, and a registry outage must not slow them down.

## Scenarios

### Scenario: registration

- **GIVEN** normal registration load
- **WHEN** a complete citizen or foreigner registration is submitted
- **THEN** the MRN is issued within 2 s, not counting the time spent waiting for the national registry
- **MEASURE** p95 of server response time minus registry call time, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: registry down

- **GIVEN** the national registry circuit breaker is open
- **WHEN** a complete citizen registration is submitted
- **THEN** the record is created as unverified within 2 s
- **MEASURE** p95 of server response time with the registry stubbed as failing, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
