---
title: Release expired reservations
description: Stock reservations whose checkout never completed are released after they expire.
status: accepted
components: [inventory]
initiated-by: [scheduler]
body-hash: 10ee3fda612af81a28243f1dfe5e4724ac1102253b19a69b301fbc6f6bf40882
---

## Purpose

Stock held by a checkout that never completed becomes sellable again: a held reservation is released
once its 15 minutes have passed (decisions/inventory/domain-logic/reservations-expire.md).

## Trigger

@actor:scheduler starts the job every minute.

## Main flow

1. The job selects reservations in `held` whose `expires_at` is in the past, at most 1,000 per run,
   oldest first.
2. For each reservation, the job decreases the variant's `held` total by its quantity with an optimistic
   update (decisions/inventory/runtime/optimistic-stock-updates.md).
3. The job marks the reservation `expired` in the same transaction.
4. The inventory module publishes `stock.availability_changed` for each variant whose availability rose, and the
   storefront read model shows the new availability.
5. The job records how many reservations it expired and how long the oldest one had been overdue.

## Edge cases

- A reservation committed by an order placed in the same second is not expired: the update checks
  `status = held`, so whichever transaction commits first wins.
- A version conflict on a busy variant is retried within the run; a reservation still not released is
  picked up by the next run.
- If more than 1,000 are due, the job runs again at once until none are left.
- An alert fires when the oldest overdue reservation is more than 5 minutes past `expires_at`, which
  means the job is not running.

## Scenarios

### Scenario: Abandoned checkout releases its stock

- **GIVEN** a reservation of 2 units in `held`, created 15 minutes and 30 seconds ago
- **WHEN** the job runs
- **THEN** the reservation is `expired` and the variant's available stock rises by 2

### Scenario: Placed order keeps its stock

- **GIVEN** a reservation whose checkout placed the order 14 minutes after it started
- **WHEN** the job runs after the 15 minutes
- **THEN** the reservation stays `committed` and no units are released

### Scenario: Reservation inside its 15 minutes is untouched

- **GIVEN** a reservation in `held` created 9 minutes ago
- **WHEN** the job runs
- **THEN** it stays `held`
