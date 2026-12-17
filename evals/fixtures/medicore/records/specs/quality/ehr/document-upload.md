title: Document upload time
description: A 25 MB document uploads within 10 s on the hospital network.
components: hospital-backend staff-web
qualifies: specs/flow/ehr/upload-clinical-document.md
---
## Purpose

Scanning at the desk must not hold up the queue.

## Scenarios

### Scenario: largest file

- **GIVEN** the hospital network
- **WHEN** a @actor:receptionist uploads a 25 MB scan
- **THEN** it is stored and on the timeline within 10 s
- **MEASURE** p95 of time from upload start to stored, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
