title: Flag low stock and expiring lots
description: Daily, stock below its reorder point and lots expiring within 60 days are flagged per location; expired lots become expired.
components: hospital-backend
initiated-by: clock
---
## Purpose

Nobody should find out at the bedside that a drug ran out or expired. Triggered by @actor:clock.

## Trigger

Daily at 06:00.

## Main flow

1. Each drug below its reorder point at a pharmacy or ward stock location is flagged for that pharmacy.
2. Each lot expiring within 60 days is flagged.
3. Each lot past its expiry date becomes expired.

## Scenarios

### Scenario: low stock

- **GIVEN** a reorder point of 50 and 40 in stock
- **WHEN** the job runs
- **THEN** the drug is flagged low at that location

### Scenario: expiring

- **GIVEN** a lot expiring in 59 days
- **WHEN** the job runs
- **THEN** it is flagged expiring
