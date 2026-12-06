title: Nightly national registry sync
description: Every night at 02:00 the registry's changes since the last successful run are applied, then failed verifications are re-checked one by one.
components: patient-registry integration
initiated-by: clock
---
## Purpose

A safety net for missed pushes: whatever @actor:national-health-id changed is applied even if a notification never arrived. Triggered by @actor:clock.

## Trigger

Daily at 02:00.

## Main flow

1. The job asks @actor:national-health-id for "changes since <last successful run>".
2. Each change is applied exactly as receive-registry-notifications does.
3. Records whose verification failed are re-checked one by one.
4. The last-successful-run timestamp advances only when the run succeeds.

## Edge cases

- A change already applied by a push is ignored.
- A failed run leaves the timestamp unchanged, so the next run covers its period.

## Scenarios

### Scenario: missed push applied

- **GIVEN** a death for national ID N that was never pushed
- **WHEN** the nightly sync runs
- **THEN** the record with N is deceased and `patient-deceased` is published

### Scenario: already pushed change ignored

- **GIVEN** a name change already applied from a push
- **WHEN** the nightly sync receives the same change
- **THEN** nothing changes and no event is published

### Scenario: failed run covered next night

- **GIVEN** a run that failed on Tuesday
- **WHEN** Wednesday's run succeeds
- **THEN** it requests changes since Monday's successful run
