title: Prescribing safety check latency
description: Safety checks complete within 500 ms at p95 when a prescription is signed.
components: hospital-backend staff-web
qualifies: specs/rule/pharmacy/prescribing-safety-checks.md specs/flow/pharmacy/prescribe-medication.md
---
## Purpose

Checks that slow prescribing get worked around.

## Scenarios

### Scenario: checks on signing

- **GIVEN** the current FDB release and normal prescribing load
- **WHEN** a @actor:physician signs a prescription
- **THEN** all safety checks complete within 500 ms
- **MEASURE** p95 of check time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
