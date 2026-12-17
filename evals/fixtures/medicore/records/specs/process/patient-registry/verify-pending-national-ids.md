title: Verify pending national IDs
description: Every 15 minutes unverified records are re-checked with the national registry; after 72 hours unverified they go to the him-officer queue.
components: hospital-backend
initiated-by: clock
---
## Purpose

A patient registered while the national registry was down must be verified as soon as it is back, and not stay unverified unnoticed. Triggered by @actor:clock.

## Trigger

Every 15 minutes.

## Main flow

1. Each unverified record is re-checked with @actor:national-health-id.
2. Confirmed: the unverified flag is removed.
3. Not yet answered: the record stays unverified and is retried on the next run.

## Edge cases

- **The registry confirms the ID but name or date of birth differ**: the registry values are saved, the change is logged with "national registry" as source and `demographics-updated` is published.
- **The registry says the ID does not exist**: the record stays unverified and an item goes to the @actor:him-officer queue.
- **Unverified for 72 hours**: one item goes to the @actor:him-officer queue, never repeated; retries continue.
- **A record already verified**: re-checking it changes nothing.

## Scenarios

### Scenario: verified on retry

- **GIVEN** a record unverified since 20 minutes ago and the registry back online
- **WHEN** the job runs
- **THEN** the unverified flag is removed

### Scenario: registry values win

- **GIVEN** an unverified record with date of birth 1990-01-02 and the registry holding 1990-02-01
- **WHEN** the job verifies it
- **THEN** the date of birth becomes 1990-02-01, the change is logged and `demographics-updated` is published

### Scenario: unknown ID

- **GIVEN** an unverified record whose national ID the registry does not know
- **WHEN** the job runs
- **THEN** the record stays unverified and an item is queued for the @actor:him-officer

### Scenario: 72 hours unverified

- **GIVEN** a record unverified for 72 hours
- **WHEN** the job runs twice more without an answer
- **THEN** exactly one item is queued for it and retries continue
