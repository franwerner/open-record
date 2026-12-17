title: Documentation latency
description: Note autosave within 500 ms, signing within 1 s, and terminology typeahead within 300 ms, each at p95.
components: hospital-backend staff-web
qualifies: specs/flow/ehr/write-clinical-note.md specs/flow/ehr/sign-note.md specs/flow/ehr/manage-problem-list.md specs/flow/ehr/record-diagnosis.md
---
## Purpose

Clinicians document all day; slow saves and searches cost care time.

## Scenarios

### Scenario: autosave

- **GIVEN** normal documentation load
- **WHEN** a draft autosaves
- **THEN** the save completes within 500 ms
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: signing

- **GIVEN** normal documentation load
- **WHEN** a note is signed
- **THEN** signing completes within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: terminology typeahead

- **GIVEN** the full SNOMED CT and ICD-10 releases loaded
- **WHEN** a @actor:physician types 3 or more letters of a term
- **THEN** suggestions appear within 300 ms
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
