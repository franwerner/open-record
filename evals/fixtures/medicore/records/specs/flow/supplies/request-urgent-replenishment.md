title: Request urgent replenishment
description: A nurse requests an urgent top-up at any time, or scans an empty OR bin to request a refill.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Some needs cannot wait for 10:00. Requested by the @actor:nurse.

## Main flow

1. The @actor:nurse requests items and quantities for their sub-stock as urgent; or, in the OR, scans an empty bin's label.
2. A requested replenishment appears for the @actor:warehouse-clerk, urgent first.

## Scenarios

### Scenario: urgent

- **GIVEN** ward 3B out of a dressing at 22:00
- **WHEN** the @actor:nurse requests 10 urgently
- **THEN** an urgent replenishment is requested

### Scenario: empty bin

- **GIVEN** an empty suture bin in the OR
- **WHEN** the @actor:nurse scans its label
- **THEN** a replenishment for the bin size is requested
