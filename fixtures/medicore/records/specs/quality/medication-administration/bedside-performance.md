title: Bedside scan and recording performance
description: The five-rights verdict after a scan and the dose recording each take at most 1 s at p95; a trained nurse scans and records a routine dose in 30 s or less.
components: medication-administration nurse-mobile
qualifies: specs/flow/medication-administration/administer-dose.md specs/rule/medication-administration/barcode-five-rights.md
---
## Purpose

Bedside scanning only works if it is faster than the workaround.

## Scenarios

### Scenario: scan verdict

- **GIVEN** a Zebra TC5x device on ward Wi-Fi under normal load
- **WHEN** the @actor:nurse scans the drug after the wristband
- **THEN** the five-rights verdict is shown within 1 s
- **MEASURE** p95 of time from scan to verdict, over the load test run and a device test on a ward
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production, plus device test before go-live

### Scenario: recording

- **GIVEN** normal load
- **WHEN** the dose is recorded as given
- **THEN** it is saved within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: routine dose

- **GIVEN** a trained @actor:nurse at the bedside
- **WHEN** they scan and record a routine oral dose
- **THEN** it takes 30 seconds or less
- **MEASURE** time from opening the dose to recorded, per participant
- **VERIFIED-IN** manual — usability testing before go-live
