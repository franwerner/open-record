title: Apply auto-stop and review policies
description: Every minute, antibiotic, IV opioid and restricted antimicrobial orders are flagged, stopped or sent for hold as auto-stop-policies requires.
components: hospital-backend
initiated-by: clock
---
## Purpose

Applies auto-stop-policies on time. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Antibiotic orders reaching day 6 are flagged to the prescriber; those reaching 7 days without renewal are discontinued.
2. IV opioid orders reaching 72 hours are flagged for review.
3. Restricted antimicrobial orders reaching 48 hours without infectious-disease approval prompt the @actor:pharmacist to put them on hold.

## Edge cases

- A renewal restarts the antibiotic count.
- Each flag is raised once.

## Scenarios

### Scenario: antibiotic stopped

- **GIVEN** an antibiotic started 7 days ago, not renewed
- **WHEN** the job runs
- **THEN** it is discontinued with reason auto-stop

### Scenario: renewed

- **GIVEN** an antibiotic renewed on day 6
- **WHEN** day 7 passes
- **THEN** it stays active
