---
title: Apply scheduled price changes
description: At the scheduled time, future prices become current prices.
status: accepted
components: [catalog]
initiated-by: [scheduler]
body-hash: 5462ed48cf13f4825bed3428c1326133c0b8475dc8ba1f8ad038f56032122800
---

## Purpose

Switch on every scheduled price change whose time has come, so a sale starts and ends on time with no
one online.

## Trigger

@actor:scheduler starts the job every minute, at second 0.

## Main flow

1. The job takes an advisory lock, so only one instance runs at a time.
2. The job selects price rows with `effective_from` at or before now that are not yet marked applied,
   oldest first, 500 at a time.
3. For each row, in one transaction, the job marks it applied and writes `variant.price_changed` to the
   outbox with the old and new amounts.
4. The job repeats step 2 until no due row remains.
5. The job records how many changes it applied and the delay between `effective_from` and applying.

## Edge cases

- A run missed because of a deploy is caught up by the next one, since every due row is selected.
- Two changes of the same variant and currency are both due: both are marked applied, and the later
  `effective_from` is the current price.
- A change cancelled by @actor:merchant before its time was deleted and is never selected.
- A row whose variant was archived is marked applied but emits nothing.
- If the delay exceeds 5 minutes for any row, an alert is raised.

## Scenarios

### Scenario: Sale starts on time

- **GIVEN** a change to 39.00 EUR effective at 00:00 UTC
- **WHEN** the job runs at 00:00 UTC
- **THEN** the variant's current price is 39.00 EUR and `variant.price_changed` is emitted once

### Scenario: Catch-up after a missed run

- **GIVEN** the runs at 00:00 and 00:01 did not happen
- **WHEN** the job runs at 00:02
- **THEN** every change due at 00:00 or 00:01 is applied in that run

### Scenario: Concurrent runs

- **GIVEN** a run still holds the lock
- **WHEN** a second instance starts
- **THEN** it exits without applying anything
